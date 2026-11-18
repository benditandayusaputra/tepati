package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	EventJastipPayment       = "JASTIP_PAYMENT_CONFIRMED"
	EventJastipLine          = "JASTIP_LINE_BOUGHT"
	EventJastipShipping      = "JASTIP_SHIPPING_PAID"
	EventJastipReceived      = "JASTIP_RECEIVED"
	EventJastipDefaulted     = "JASTIP_ORDER_DEFAULTED"
	EventJastipLateCancelled = "JASTIP_LATE_CANCELLED"

	noTag = ""
)

type JastipRepository interface {
	JastipPayment(ctx context.Context, paymentID uuid.UUID) (JastipPaymentFacts, error)
	JastipLine(ctx context.Context, lineID uuid.UUID) (JastipLineFacts, error)
	JastipOrder(ctx context.Context, orderID uuid.UUID) (JastipOrderFacts, error)
	JastipEnding(ctx context.Context, orderID uuid.UUID) (JastipEndingFacts, error)
}

type JastipEndingFacts struct {
	JastiperID                     uuid.UUID
	Number                         string
	GoodsBought, Fee, Compensation int64
	IsFixedPrice                   bool
}

type JastipPaymentFacts struct {
	JastiperID  uuid.UUID
	Number      string
	Amount      int64
	Method      string
	IsRefund    bool
	IsConfirmed bool
}

type JastipLineFacts struct {
	JastiperID   uuid.UUID
	Number       string
	Total        int64
	IsBought     bool
	IsFixedPrice bool
}

type JastipOrderFacts struct {
	JastiperID    uuid.UUID
	Number        string
	Goods         int64
	Fee           int64
	Shipping      int64
	ShippingModel string
}

func (s *Service) jastipHandlers() map[string]eventHandler {
	return map[string]eventHandler{
		EventJastipPayment:       s.jastipPayment,
		EventJastipLine:          s.jastipLine,
		EventJastipShipping:      s.jastipShipping,
		EventJastipReceived:      s.jastipReceived,
		EventJastipDefaulted:     s.jastipDefaulted,
		EventJastipLateCancelled: s.jastipLateCancelled,
	}
}

func (s *Service) jastipPayment(ctx context.Context, repo Repository, paymentID uuid.UUID) error {
	facts, err := repo.JastipPayment(ctx, paymentID)
	if err != nil || !facts.IsConfirmed {
		return err
	}
	cash := domain.CashAccountFor(facts.Method)
	journal := domain.JastipPaymentReceived(facts.Amount, cash, noTag)
	description := "Pembayaran pemesan " + facts.Number
	if facts.IsRefund {
		journal, description = domain.JastipRefundPaid(facts.Amount, cash, noTag), "Pengembalian dana "+facts.Number
	}
	return s.postJastip(ctx, repo, autoEntry{orgID: facts.JastiperID, sourceType: EventJastipPayment, sourceID: paymentID, sourceNumber: facts.Number, description: description, confirmation: domain.CounterpartyConfirmed}, journal)
}

func (s *Service) postJastip(ctx context.Context, repo Repository, entry autoEntry, journal *domain.Builder) error {
	book, isNew, err := s.activeBook(ctx, repo, entry)
	if err != nil || !isNew {
		return err
	}
	return s.postAuto(ctx, repo, book, entry, journal)
}

func (s *Service) jastipLine(ctx context.Context, repo Repository, lineID uuid.UUID) error {
	facts, err := repo.JastipLine(ctx, lineID)
	if err != nil || !facts.IsBought {
		return err
	}
	journal := domain.JastipPurchase(facts.Total, facts.IsFixedPrice, domain.Cash, noTag)
	return s.postJastip(ctx, repo, autoEntry{orgID: facts.JastiperID, sourceType: EventJastipLine, sourceID: lineID, sourceNumber: facts.Number, description: "Nota Belanja " + facts.Number}, journal)
}

func (s *Service) jastipShipping(ctx context.Context, repo Repository, orderID uuid.UUID) error {
	facts, err := repo.JastipOrder(ctx, orderID)
	if err != nil || facts.Shipping == 0 {
		return err
	}
	journal := domain.JastipShippingPaid(facts.Shipping, facts.ShippingModel, domain.Cash, noTag)
	return s.postJastip(ctx, repo, autoEntry{orgID: facts.JastiperID, sourceType: EventJastipShipping, sourceID: orderID, sourceNumber: facts.Number, description: "Ongkir " + facts.Number}, journal)
}

func (s *Service) jastipReceived(ctx context.Context, repo Repository, orderID uuid.UUID) error {
	facts, err := repo.JastipOrder(ctx, orderID)
	if err != nil {
		return err
	}
	journal := domain.JastipReceived(domain.JastipBill{Goods: facts.Goods, Fee: facts.Fee, Shipping: facts.Shipping, ShippingModel: facts.ShippingModel}, noTag)
	return s.postJastip(ctx, repo, autoEntry{orgID: facts.JastiperID, sourceType: EventJastipReceived, sourceID: orderID, sourceNumber: facts.Number, description: "Barang diterima pemesan " + facts.Number, confirmation: domain.CounterpartyConfirmed}, journal)
}

func keptGoods(facts JastipEndingFacts) int64 {
	if facts.IsFixedPrice {
		return 0
	}
	return facts.GoodsBought
}

func (s *Service) jastipDefaulted(ctx context.Context, repo Repository, orderID uuid.UUID) error {
	facts, err := repo.JastipEnding(ctx, orderID)
	if err != nil {
		return err
	}
	journal := domain.JastipBuyerDefault(domain.JastipDefault{Goods: keptGoods(facts), Fee: facts.Fee, Compensation: facts.Compensation}, noTag)
	if journal.IsEmpty() {
		return nil
	}
	return s.postJastip(ctx, repo, autoEntry{orgID: facts.JastiperID, sourceType: EventJastipDefaulted, sourceID: orderID, sourceNumber: facts.Number, description: "Wanprestasi pemesan " + facts.Number}, journal)
}

func (s *Service) jastipLateCancelled(ctx context.Context, repo Repository, orderID uuid.UUID) error {
	facts, err := repo.JastipEnding(ctx, orderID)
	if err != nil {
		return err
	}
	journal := domain.JastipGoodsKept(keptGoods(facts), noTag)
	if journal.IsEmpty() {
		return nil
	}
	return s.postJastip(ctx, repo, autoEntry{orgID: facts.JastiperID, sourceType: EventJastipLateCancelled, sourceID: orderID, sourceNumber: facts.Number, description: "Barang tetap pada jastiper " + facts.Number}, journal)
}
