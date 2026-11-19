package demo

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	deliveryusecase "github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	proposaldomain "github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	proposalusecase "github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

const (
	cakeShelfLifeDays = 4
	cakeRetailPrice   = 12_000
	cakeDepositPrice  = 10_000
	breadRetailPrice  = 2_000
	breadOfferDeposit = 1_800
	breadCounterOffer = 1_700
	cakeOfferDay      = 20
	cakeAcceptDay     = 21
	breadOfferDay     = 26
	breadCounterDay   = 27
	closureLeadDays   = 7
	planLead          = time.Hour
	standingStart     = 6*60 + 30
	standingEnd       = 7*60 + 30
	localLayout       = "2006-01-02T15:04"
	closureReason     = "Libur keluarga, warung tutup sehari."
)

var cakeSpec = productSpec{"BOL-0001", "Bolu Pandan", "ROTI_KUE_BASAH", cakeShelfLifeDays, cakeRetailPrice, cakeDepositPrice}

func signedProposalActor(userID uuid.UUID) proposalusecase.Actor {
	return proposalusecase.Actor{UserID: userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: passwordStepUp}
}

func dailyTerms() proposaldomain.Terms {
	return proposaldomain.Terms{
		SettlementSchedule: proposaldomain.ScheduleOnCount, CountRhythm: proposaldomain.RhythmDaily, NoticeCutoffDays: noticeCutoffDays,
		NoticeCutoffMinutes: proposaldomain.DefaultCutoffMinute, FailedDeliveryFee: proposaldomain.DefaultFailedFee,
	}
}

func depositOffer(productID uuid.UUID, retail, deposit int64, message string) proposalusecase.OfferInput {
	return proposalusecase.OfferInput{Terms: dailyTerms(), Message: message, Items: []proposalusecase.ItemInput{
		{ProductID: productID, PricingModel: proposaldomain.ModelFixedDeposit, RetailPrice: retail, DepositPrice: &deposit},
	}}
}

func (s *seeder) proposePartnerships() error {
	s.at(cakeOfferDay, morningMinute)
	cake, err := s.product(s.cast.dewi, cakeSpec)
	if err != nil {
		return err
	}
	cakeOffer := depositOffer(cake, cakeRetailPrice, cakeDepositPrice, "Bolu pandan kami dibuat tiap pagi tanpa pengawet.")
	cakeID, err := s.submitProposal(s.cast.dewi, s.cast.store, cakeOffer)
	if err != nil {
		return err
	}
	s.at(cakeAcceptDay, morningMinute)
	if err := s.Services.Proposals.Accept(s.ctx, signedProposalActor(s.cast.store.userID), cakeID, true); err != nil {
		return fmt.Errorf("accept proposal: %w", err)
	}
	s.at(breadOfferDay, morningMinute)
	breadID, err := s.submitProposal(s.cast.consignor, s.cast.rina, depositOffer(s.goods.bread, breadRetailPrice, breadOfferDeposit, "Roti manis kami laris di dua toko di Lowokwaru."))
	if err != nil {
		return err
	}
	s.at(breadCounterDay, morningMinute)
	counter := depositOffer(s.goods.bread, breadRetailPrice, breadCounterOffer, "Bisa kami coba bila harga setor sedikit turun.")
	if err := s.Services.Proposals.Counter(s.ctx, signedProposalActor(s.cast.rina.userID), breadID, counter); err != nil {
		return fmt.Errorf("counter proposal: %w", err)
	}
	return nil
}

func (s *seeder) submitProposal(from, to member, offer proposalusecase.OfferInput) (uuid.UUID, error) {
	id, err := s.Services.Proposals.Submit(s.ctx, signedProposalActor(from.userID), proposalusecase.SubmitInput{
		TargetOrgID: to.orgID, Kind: proposaldomain.KindNew, Offer: offer,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("submit proposal: %w", err)
	}
	return id, nil
}

func (s *seeder) planAhead() error {
	s.Clock.Set(s.Today.Add(-planLead))
	closed := s.openDayAfter(closureLeadDays - 1)
	_, err := s.Services.Schedule.AnnounceClosure(s.ctx, scheduleusecase.Actor{UserID: s.cast.store.userID}, scheduleusecase.ClosureRequest{
		Kind: scheduledomain.ClosurePlanned, StartsLocal: closed.Format(localLayout), EndsLocal: closed.AddDate(0, 0, 1).Format(localLayout),
		Reason: closureReason,
	})
	if err != nil {
		return fmt.Errorf("announce closure: %w", err)
	}
	confirmed, err := s.requestDelivery(s.goods.sriBread, s.openDayAfter(0))
	if err != nil {
		return err
	}
	if err := s.Services.Deliveries.Confirm(s.ctx, deliveryusecase.Actor{UserID: s.cast.store.userID}, confirmed); err != nil {
		return fmt.Errorf("confirm delivery plan: %w", err)
	}
	_, err = s.requestDelivery(s.goods.dartoBread, s.openDayAfter(1))
	return err
}

func (s *seeder) openDayAfter(skip int) time.Time {
	day := s.Today.In(s.zone)
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, s.zone)
	for found := -1; found < skip; {
		day = day.AddDate(0, 0, 1)
		if day.Weekday() != time.Sunday {
			found++
		}
	}
	return day
}

func (s *seeder) requestDelivery(partnershipID uuid.UUID, day time.Time) (uuid.UUID, error) {
	start, end := day.Add(standingStart*time.Minute), day.Add(standingEnd*time.Minute)
	planID, err := s.Services.Deliveries.Request(s.ctx, deliveryusecase.Actor{UserID: s.cast.consignor.userID}, deliveryusecase.RequestInput{
		PartnershipID: partnershipID, StartLocal: start.Format(localLayout), EndLocal: end.Format(localLayout),
		ExpectedItems: "Roti Manis 20 bungkus",
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("request delivery plan: %w", err)
	}
	return planID, nil
}
