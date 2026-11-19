package demo

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store/scheduledb"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const (
	breadShelfLifeDays = 2
	chipsShelfLifeDays = 60
	noticeCutoffDays   = 1
	noticeCutoffMinute = 17 * 60
	openMinute         = 6 * 60
	closeMinute        = 21 * 60
	receiveUntilMinute = 9 * 60
)

type term struct {
	productID     uuid.UUID
	model         string
	retailPrice   int64
	depositPrice  int64
	commissionBPS int32
}

type goods struct {
	bread      uuid.UUID
	chips      uuid.UUID
	sriBread   uuid.UUID
	dartoBread uuid.UUID
	sriChips   uuid.UUID
}

type minuteRange struct {
	Start int
	End   int
}

type productSpec struct {
	sku           string
	name          string
	category      string
	shelfLifeDays int32
	retailPrice   int64
	depositPrice  int64
}

var (
	breadSpec = productSpec{"ROT-0001", "Roti Manis", "ROTI_KUE_BASAH", breadShelfLifeDays, 2_000, 1_750}
	chipsSpec = productSpec{"KER-0001", "Keripik Pedas", "KERIPIK_KERUPUK", chipsShelfLifeDays, 15_000, 12_000}
)

func (s *seeder) createGoods() error {
	var err error
	s.goods.bread, err = s.product(s.cast.consignor, breadSpec)
	if err == nil {
		s.goods.chips, err = s.product(s.cast.lilis, chipsSpec)
	}
	if err != nil {
		return err
	}
	bread := term{productID: s.goods.bread, model: "FIXED_DEPOSIT", retailPrice: 2000, depositPrice: 1750}
	chips := term{productID: s.goods.chips, model: "COMMISSION", retailPrice: 15000, commissionBPS: 2000}
	steps := []struct {
		target   *uuid.UUID
		store    member
		supplier member
		schedule string
		terms    term
	}{
		{&s.goods.sriBread, s.cast.store, s.cast.consignor, "ON_COUNT", bread},
		{&s.goods.dartoBread, s.cast.darto, s.cast.consignor, "ON_COUNT", bread},
		{&s.goods.sriChips, s.cast.store, s.cast.lilis, "WEEKLY", chips},
	}
	for _, step := range steps {
		if *step.target, err = s.partnership(step.store.orgID, step.supplier.orgID, step.schedule, step.terms); err != nil {
			return err
		}
	}
	return errors.Join(s.storeHours(s.cast.store.orgID, time.Sunday), s.storeHours(s.cast.darto.orgID, time.Sunday))
}

func (s *seeder) product(consignor member, spec productSpec) (uuid.UUID, error) {
	id := uuid.New()
	err := testhooksdb.New(s.Pool).InsertProduct(s.ctx, testhooksdb.InsertProductParams{
		ID: id, ConsignorOrgID: consignor.orgID, Sku: spec.sku, Name: spec.name, CategoryCode: spec.category, Unit: "bungkus",
		ShelfLifeDays: &spec.shelfLifeDays, IsPerishable: spec.shelfLifeDays <= breadShelfLifeDays, CreatedAt: s.Clock.Now(),
	})
	if err == nil {
		err = demodb.New(s.Pool).SetProductPrices(s.ctx, demodb.SetProductPricesParams{
			RetailPrice: spec.retailPrice, DepositPrice: spec.depositPrice, ID: id,
		})
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("demo product %s: %w", spec.sku, err)
	}
	return id, s.productPhoto(consignor.userID, id, spec.name)
}

func (s *seeder) partnership(storeID, consignorID uuid.UUID, schedule string, terms term) (uuid.UUID, error) {
	queries := testhooksdb.New(s.Pool)
	id, agreementID, at := uuid.New(), uuid.New(), s.Clock.Now()
	err := queries.InsertPartnership(s.ctx, testhooksdb.InsertPartnershipParams{ID: id, ConsignorOrgID: consignorID, StoreOrgID: storeID, CreatedAt: at})
	if err == nil {
		err = queries.InsertAgreement(s.ctx, testhooksdb.InsertAgreementParams{
			ID: agreementID, PartnershipID: id, NoticeCutoffDays: noticeCutoffDays, NoticeCutoffTime: noticeCutoffMinute, CreatedAt: at,
		})
	}
	if err == nil {
		err = queries.SetAgreementSchedule(s.ctx, testhooksdb.SetAgreementScheduleParams{SettlementSchedule: schedule, PartnershipID: id})
	}
	if err == nil {
		err = queries.InsertAgreementItem(s.ctx, itemOf(agreementID, terms))
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("demo partnership: %w", err)
	}
	return id, nil
}

func itemOf(agreementID uuid.UUID, terms term) testhooksdb.InsertAgreementItemParams {
	item := testhooksdb.InsertAgreementItemParams{
		ID: uuid.New(), AgreementID: agreementID, ProductID: terms.productID, PricingModel: terms.model, RetailPrice: terms.retailPrice,
	}
	if terms.model == "COMMISSION" {
		item.CommissionBps = &terms.commissionBPS
	} else {
		item.DepositPrice = &terms.depositPrice
	}
	return item
}

func (s *seeder) storeHours(storeID uuid.UUID, closed time.Weekday) error {
	queries := scheduledb.New(s.Pool)
	effectiveFrom := s.dayAt(0, 0).AddDate(0, 0, -1)
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		open, receiving := []minuteRange{{openMinute, closeMinute}}, []minuteRange{{openMinute, receiveUntilMinute}}
		if weekday == closed {
			open, receiving = []minuteRange{}, []minuteRange{}
		}
		openJSON, openErr := json.Marshal(open)
		receivingJSON, receivingErr := json.Marshal(receiving)
		day, dayErr := database.Int32(int(weekday))
		err := errors.Join(openErr, receivingErr, dayErr)
		if err == nil {
			err = queries.InsertStoreHours(s.ctx, scheduledb.InsertStoreHoursParams{
				OrganizationID: storeID, Version: 1, EffectiveFrom: effectiveFrom, Weekday: day,
				OpenRanges: openJSON, ReceivingRanges: receivingJSON, CreatedAt: s.Clock.Now(),
			})
		}
		if err != nil {
			return fmt.Errorf("demo store hours: %w", err)
		}
	}
	return nil
}
