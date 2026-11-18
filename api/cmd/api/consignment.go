package main

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/assembly"
	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	counthttp "github.com/benditandayusaputra/tepati/api/internal/count/adapter/http"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	deliveryhttp "github.com/benditandayusaputra/tepati/api/internal/delivery/adapter/http"
	deliveryusecase "github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	directoryhttp "github.com/benditandayusaputra/tepati/api/internal/directory/adapter/http"
	directorystore "github.com/benditandayusaputra/tepati/api/internal/directory/adapter/store"
	directoryusecase "github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	disputehttp "github.com/benditandayusaputra/tepati/api/internal/dispute/adapter/http"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	drophttp "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/http"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	jastipdocuments "github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/documents"
	jastiphttp "github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/http"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	klghttp "github.com/benditandayusaputra/tepati/api/internal/klg/adapter/http"
	klgstore "github.com/benditandayusaputra/tepati/api/internal/klg/adapter/store"
	klgusecase "github.com/benditandayusaputra/tepati/api/internal/klg/usecase"
	ledgerdocuments "github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/documents"
	ledgerhttp "github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/http"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	partnershiphttp "github.com/benditandayusaputra/tepati/api/internal/partnership/adapter/http"
	partnershipstore "github.com/benditandayusaputra/tepati/api/internal/partnership/adapter/store"
	partnershipusecase "github.com/benditandayusaputra/tepati/api/internal/partnership/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/qrcode"
	producthttp "github.com/benditandayusaputra/tepati/api/internal/product/adapter/http"
	productstore "github.com/benditandayusaputra/tepati/api/internal/product/adapter/store"
	productusecase "github.com/benditandayusaputra/tepati/api/internal/product/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/documents"
	proposalhttp "github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/http"
	proposalstore "github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/store"
	proposalusecase "github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	settlementhttp "github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/http"
	settlementstore "github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	stockhttp "github.com/benditandayusaputra/tepati/api/internal/stock/adapter/http"
	stockstore "github.com/benditandayusaputra/tepati/api/internal/stock/adapter/store"
	stockusecase "github.com/benditandayusaputra/tepati/api/internal/stock/usecase"
)

type consignment struct {
	disputes    *disputeusecase.Service
	deliveries  *deliveryusecase.Service
	proposals   *proposalusecase.Service
	drops       *dropusecase.Service
	counts      *countusecase.Service
	settlements *settlementusecase.Service
	ledger      *ledgerusecase.Service
	jastip      *jastipusecase.Service
}

type consignmentDeps struct {
	auth      *authhttp.Handler
	documents *documentusecase.Service
	schedule  *scheduleusecase.Service
}

func registerConsignment(app *fiber.App, k kit, deps consignmentDeps) (consignment, error) {
	products := &productusecase.Service{Store: productstore.New(k.pool), Clock: k.clock, IDs: k.ids, QR: qrcode.Encoder{}, AppBaseURL: k.cfg.AppBaseURL}
	producthttp.NewHandler(products, deps.auth, k.responder, k.logger).Register(app)
	directory := &directoryusecase.Service{Repository: directorystore.New(k.pool), Clock: k.clock}
	directoryhttp.NewHandler(directory, deps.auth, k.responder, k.logger).Register(app)
	profiles := &directoryusecase.Profiles{Reader: directorystore.New(k.pool)}
	directoryhttp.NewProfileHandler(profiles, k.responder, k.logger).Register(app)
	proposals, err := proposalstore.New(k.pool, k.ids)
	if err != nil {
		return consignment{}, err
	}
	modules := consignment{proposals: &proposalusecase.Service{
		Store: proposals, Documents: documents.Signer{Service: deps.documents}, Clock: k.clock, IDs: k.ids,
	}}
	proposalhttp.NewHandler(modules.proposals, deps.auth, k.responder, k.logger).Register(app)
	partnerships := &partnershipusecase.Service{Store: partnershipstore.New(k.pool, k.ids), Clock: k.clock}
	partnershiphttp.NewHandler(partnerships, deps.auth, k.responder, k.logger).Register(app)
	if err := modules.registerOperations(app, k, deps); err != nil {
		return consignment{}, err
	}
	stock := &stockusecase.Service{Repository: stockstore.New(k.pool), Clock: k.clock}
	stockhttp.NewHandler(stock, deps.auth, k.responder, k.logger).Register(app)
	return modules, nil
}

func (m *consignment) registerOperations(app *fiber.App, k kit, deps consignmentDeps) error {
	inPerson := &klgusecase.Service{Repository: klgstore.New(k.pool), Master: k.cfg.InPersonMaster, Clock: k.clock}
	klghttp.NewHandler(inPerson, deps.auth, k.responder, k.logger).Register(app)
	ops, err := assembly.NewOperations(assembly.OperationsDeps{
		Pool: k.pool, InPerson: inPerson, Sealer: k.sealWriter, Schedule: deps.schedule, Clock: k.clock, IDs: k.ids,
	})
	if err != nil {
		return err
	}
	m.disputes, m.drops, m.settlements, m.counts = ops.Disputes, ops.Drops, ops.Settlements, ops.Counts
	m.deliveries, m.ledger = ops.Deliveries, ops.Ledger
	m.ledger.Publisher = ledgerdocuments.Publisher{Service: deps.documents}
	m.jastip = ops.Jastip
	m.jastip.Publisher = jastipdocuments.Publisher{Service: deps.documents}
	jastiphttp.NewHandler(m.jastip, deps.auth, k.responder, k.logger).Register(app)
	ledgerhttp.NewHandler(m.ledger, deps.auth, k.responder, k.logger).Register(app)
	deliveryhttp.NewHandler(m.deliveries, deps.auth, k.responder, k.logger).Register(app)
	drophttp.NewHandler(m.drops, deps.auth, k.responder, k.logger).Register(app)
	settlementhttp.NewHandler(m.settlements, deps.auth, k.responder, k.logger).Register(app)
	counthttp.NewHandler(m.counts, deps.auth, k.responder, k.logger).Register(app)
	disputehttp.NewHandler(m.disputes, deps.auth, k.responder, k.logger).Register(app)
	return nil
}

func bySubject(apply func(context.Context, uuid.UUID) error) deadline.Handler {
	return deadline.HandlerFunc(func(ctx context.Context, due deadline.Due) error {
		return apply(ctx, due.SubjectID)
	})
}

func (m consignment) registerDeadlines(engine *deadline.Engine) {
	engine.Register(proposalstore.KindProposalExpiry, bySubject(m.proposals.Expire))
	engine.Register(dropusecase.DeadlineDeemed, bySubject(m.drops.ConfirmByDeadline))
	engine.Register(dropusecase.DeadlineTransit, bySubject(m.drops.CancelStaleWaybill))
	engine.Register(countusecase.DeadlineDeemed, bySubject(m.counts.ConfirmByDeadline))
	engine.Register(settlementusecase.DeadlinePaymentDeemed, bySubject(m.settlements.DeemPayment))
	engine.Register(disputeusecase.DeadlineRespond, bySubject(m.disputes.RespondDeadline))
	engine.Register(disputeusecase.DeadlineEscalation, bySubject(m.disputes.EscalationDeadline))
	engine.Register(deliveryusecase.DeadlineAnswer, bySubject(m.deliveries.ExpireAnswer))
	engine.Register(deliveryusecase.DeadlineProposal, bySubject(m.deliveries.ExpireProposal))
	engine.Register(deliveryusecase.DeadlineFailedCharge, bySubject(m.deliveries.ChargeAfterWindow))
	engine.Register(deliveryusecase.DeadlineChargeFallback, bySubject(m.settlements.IssueChargeFallback))
	m.registerStanding(engine)
	m.registerDepreciation(engine)
	m.registerJastip(engine)
	zones := map[uuid.UUID]string{}
	for _, zone := range settlementusecase.Zones {
		zones[settlementstore.ZoneSubject(zone)] = zone
	}
	engine.Register(settlementusecase.DeadlinePeriodic, deadline.HandlerFunc(func(ctx context.Context, due deadline.Due) error {
		zone, found := zones[due.SubjectID]
		if !found {
			return nil
		}
		return m.settlements.IssuePeriodic(ctx, zone)
	}))
}

func (m consignment) registerStanding(engine *deadline.Engine) {
	zones := map[uuid.UUID]string{}
	for _, zone := range deliveryusecase.Zones {
		zones[deliveryusecase.ZoneSubject(zone)] = zone
	}
	engine.Register(deliveryusecase.DeadlineStanding, deadline.HandlerFunc(func(ctx context.Context, due deadline.Due) error {
		zone, found := zones[due.SubjectID]
		if !found {
			return nil
		}
		return m.deliveries.GenerateStanding(ctx, zone)
	}))
}

func (m consignment) registerDepreciation(engine *deadline.Engine) {
	zones := map[uuid.UUID]string{}
	for _, zone := range ledgerusecase.Zones {
		zones[ledgerusecase.ZoneSubject(zone)] = zone
	}
	engine.Register(ledgerusecase.DeadlineDepreciation, deadline.HandlerFunc(func(ctx context.Context, due deadline.Due) error {
		zone, found := zones[due.SubjectID]
		if !found {
			return nil
		}
		return m.ledger.RunDepreciation(ctx, zone)
	}))
}

func (m consignment) registerJastip(engine *deadline.Engine) {
	engine.Register(jastipusecase.DeadlineUpfront, bySubject(m.jastip.ExpireUpfront))
	engine.Register(jastipusecase.DeadlineApproval, bySubject(m.jastip.ExpireApproval))
	engine.Register(jastipusecase.DeadlineBill, bySubject(m.jastip.DeemBill))
	engine.Register(jastipusecase.DeadlineUndecided, bySubject(m.jastip.DecideUndecided))
	engine.Register(jastipusecase.DeadlineRefund, bySubject(m.jastip.RefundDue))
	engine.Register(jastipusecase.DeadlineFreeze, bySubject(m.jastip.FreezeOverdue))
	engine.Register(jastipusecase.DeadlineSessionClose, bySubject(m.jastip.CloseAtDeadline))
	engine.Register(jastipusecase.DeadlineSessionShop, bySubject(m.jastip.StartShopping))
	engine.Register(jastipusecase.DeadlineSessionDeliver, bySubject(m.jastip.FinishShopping))
	engine.Register(jastipusecase.DeadlineSettleFirst, bySubject(m.jastip.RemindSettlement))
	engine.Register(jastipusecase.DeadlineSettleSecond, bySubject(m.jastip.RemindSettlement))
}
