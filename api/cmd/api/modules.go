package main

import (
	"context"
	"log/slog"
	"time"
	_ "time/tzdata"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	deliveryusecase "github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	documenthttp "github.com/benditandayusaputra/tepati/api/internal/document/adapter/http"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filehttp "github.com/benditandayusaputra/tepati/api/internal/files/adapter/http"
	filestore "github.com/benditandayusaputra/tepati/api/internal/files/adapter/store"
	fileusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	orghttp "github.com/benditandayusaputra/tepati/api/internal/org/adapter/http"
	orgstore "github.com/benditandayusaputra/tepati/api/internal/org/adapter/store"
	orgusecase "github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	systemclock "github.com/benditandayusaputra/tepati/api/internal/platform/clock"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/files"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	"github.com/benditandayusaputra/tepati/api/internal/platform/secretbox"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks"
)

const sealCheckHourWIB, sealCheckMinuteWIB = 0, 20

type kitParts struct {
	clock     testhooks.Clock
	ids       idgen.UUIDv7
	mail      *mail.Worker
	responder httpx.Responder
	logger    *slog.Logger
}

type kit struct {
	kitParts
	cfg         config.Config
	pool        *pgxpool.Pool
	keyring     seal.Keyring
	sealWriter  seal.Writer
	sealChecker seal.Checker
	storage     files.DiskStorage
	cipher      secretbox.Box
}

func newKit(cfg config.Config, pool *pgxpool.Pool, parts kitParts) (kit, error) {
	keyring, err := seal.NewKeyring(cfg.SealPrivateKey)
	if err != nil {
		return kit{}, err
	}
	storage, err := files.NewDiskStorage(cfg.FilesDir)
	if err != nil {
		return kit{}, err
	}
	cipher, err := secretbox.New(cfg.PaymentDataKey, random.Source{})
	if err != nil {
		return kit{}, err
	}
	return kit{
		kitParts: parts, cfg: cfg, pool: pool, keyring: keyring, storage: storage, cipher: cipher,
		sealWriter:  seal.NewWriter(keyring, parts.ids),
		sealChecker: seal.NewChecker(pool, keyring.PublicKeys(), parts.logger),
	}, nil
}

type modules struct {
	documents   testhooks.DocumentOfferer
	deadlines   *deadline.Engine
	hub         *notify.Hub
	settlements *settlementusecase.Service
	drops       *dropusecase.Service
	counts      *countusecase.Service
	deliveries  *deliveryusecase.Service
	ledger      *ledgerusecase.Service
	jastip      *jastipusecase.Service
	files       fileusecase.Service
	consigned   consignment
	schedule    *scheduleusecase.Service
}

func registerModules(app *fiber.App, k kit) (modules, error) {
	auth, err := newAuthHandler(authModule{cfg: k.cfg, pool: k.pool, clock: k.clock, ids: k.ids, mail: k.mail, responder: k.responder, logger: k.logger})
	if err != nil {
		return modules{}, err
	}
	auth.Register(app)
	fileService := fileusecase.Service{
		Repository: filestore.New(k.pool), Storage: k.storage, Processor: filestore.Processor{}, Clock: k.clock, IDs: k.ids,
	}
	filehttp.NewHandler(fileService, auth, k.responder, k.logger).Register(app)
	orgService := orgusecase.NewService(orgusecase.Dependencies{
		Store: orgstore.New(k.pool), Clock: k.clock, IDs: k.ids, Cipher: k.cipher, Mail: k.mail, AppBaseURL: k.cfg.AppBaseURL,
	})
	orghttp.NewHandler(orgService, auth, k.responder, k.logger).Register(app)
	schedule, scheduleHandler := newScheduleModule(k, auth)
	scheduleHandler.Register(app)
	documents, documentHandler, err := newDocumentModule(k, auth)
	if err != nil {
		return modules{}, err
	}
	documentHandler.Register(app)
	documenthttp.RegisterSealKeys(app, k.responder, k.keyring.PublicKeys())
	consigned, err := registerConsignment(app, k, consignmentDeps{auth: auth, documents: documents, schedule: schedule})
	if err != nil {
		return modules{}, err
	}
	engine := deadline.NewEngine(k.pool, k.clock, k.logger)
	consigned.registerDeadlines(engine)
	hub := notify.NewHub(k.pool, k.logger)
	if err := registerInbox(app, k, inboxDeps{auth: auth, hub: hub}); err != nil {
		return modules{}, err
	}
	return modules{
		documents: documents, deadlines: engine, hub: hub, settlements: consigned.settlements, drops: consigned.drops, counts: consigned.counts,
		deliveries: consigned.deliveries, ledger: consigned.ledger, jastip: consigned.jastip, files: fileService,
		consigned: consigned, schedule: schedule,
	}, nil
}

func runDailySealCheck(ctx context.Context, checker seal.Checker, logger *slog.Logger) {
	systemClock := systemclock.System{}
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		logger.Error("load seal check zone", slog.String("error", err.Error()))
		return
	}
	for {
		timer := time.NewTimer(nextRun(systemClock.Now().In(location)).Sub(systemClock.Now()))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			broken, err := checker.VerifyAllChains(ctx)
			logger.Info("daily seal check", slog.Int("broken_chains", broken), slog.Any("error", err))
		}
	}
}

func nextRun(now time.Time) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), sealCheckHourWIB, sealCheckMinuteWIB, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
