package main

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	counthttp "github.com/benditandayusaputra/tepati/api/internal/count/adapter/http"
	countstore "github.com/benditandayusaputra/tepati/api/internal/count/adapter/store"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	directoryhttp "github.com/benditandayusaputra/tepati/api/internal/directory/adapter/http"
	directorystore "github.com/benditandayusaputra/tepati/api/internal/directory/adapter/store"
	directoryusecase "github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	drophttp "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/http"
	dropstore "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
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
	proposals   *proposalusecase.Service
	drops       *dropusecase.Service
	counts      *countusecase.Service
	settlements *settlementusecase.Service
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
	drops, err := dropstore.New(k.pool, k.sealWriter, k.ids)
	if err != nil {
		return err
	}
	m.drops = &dropusecase.Service{Store: drops, Calendar: deps.schedule, Clock: k.clock, IDs: k.ids}
	drophttp.NewHandler(m.drops, deps.auth, k.responder, k.logger).Register(app)
	m.settlements = &settlementusecase.Service{Store: settlementstore.New(k.pool, k.ids), Clock: k.clock, IDs: k.ids}
	settlementhttp.NewHandler(m.settlements, deps.auth, k.responder, k.logger).Register(app)
	counts, err := countstore.New(k.pool, k.ids)
	if err != nil {
		return err
	}
	m.counts = &countusecase.Service{Store: counts, Settlements: m.settlements, Clock: k.clock, IDs: k.ids}
	counthttp.NewHandler(m.counts, deps.auth, k.responder, k.logger).Register(app)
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
