package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"

	systemclock "github.com/benditandayusaputra/tepati/api/internal/platform/clock"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/logging"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks"
)

const (
	maxBodyBytes    = 1<<20 + 64<<10
	shutdownTimeout = 10 * time.Second
)

func main() {
	logger := logging.New(os.Stdout)
	if err := run(logger); err != nil {
		logger.Error("api stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.FromEnvironment()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if isDemoCommand(os.Args) {
		return runDemo(ctx, cfg, pool, logger)
	}
	server, err := assemble(cfg, pool, logger)
	if err != nil {
		return err
	}
	if err := server.background.settlements.EnsurePeriodicRuns(ctx); err != nil {
		return err
	}
	if err := server.background.deliveries.EnsureStandingRuns(ctx); err != nil {
		return err
	}
	if err := server.background.ledger.EnsureDepreciationRuns(ctx); err != nil {
		return err
	}
	go server.mailWorker.Run(ctx)
	go server.background.deadlines.Run(ctx)
	go server.background.hub.Run(ctx)
	go runDailySealCheck(ctx, server.sealChecker, logger)
	logger.Info("api listening", slog.String("address", cfg.HTTPAddress), slog.String("environment", string(cfg.Environment)))
	return server.app.Listen(cfg.HTTPAddress, fiber.ListenConfig{
		GracefulContext: ctx, DisableStartupMessage: true, ShutdownTimeout: shutdownTimeout,
	})
}

type server struct {
	app         *fiber.App
	mailWorker  *mail.Worker
	sealChecker seal.Checker
	background  modules
}

func assemble(cfg config.Config, pool *pgxpool.Pool, logger *slog.Logger) (server, error) {
	hooks := testhooks.New()
	clock := hooks.Clock()
	transportClock := systemclock.System{}
	ids := idgen.UUIDv7{}
	responder := httpx.Responder{Clock: clock}
	renderer, err := mail.NewRenderer()
	if err != nil {
		return server{}, err
	}
	worker := mail.NewWorker(pool, mailSender(cfg), renderer, clock, logger)
	app := newApp(responder, logger)
	app.Use(recover.New(), httpx.RequestIDMiddleware(ids), logging.AccessLog(logger, transportClock))
	app.Use(proxysign.Middleware(proxysign.NewVerifier(cfg.ProxySecret, transportClock), responder))
	app.Get("/health", healthHandler(pool, responder))
	kit, err := newKit(cfg, pool, kitParts{clock: clock, ids: ids, mail: worker, responder: responder, logger: logger})
	if err != nil {
		return server{}, err
	}
	modules, err := registerModules(app, kit)
	if err != nil {
		return server{}, err
	}
	deps := testhooks.Deps{
		Pool: pool, Environment: cfg.Environment, Hasher: newHasher(cfg), IDs: ids, Documents: modules.documents, Deadlines: modules.deadlines,
		Drops: modules.drops, Counts: modules.counts,
	}
	if err := hooks.Mount(app, deps); err != nil {
		return server{}, err
	}
	return server{app: app, mailWorker: worker, sealChecker: kit.sealChecker, background: modules}, nil
}

func newApp(responder httpx.Responder, logger *slog.Logger) *fiber.App {
	return fiber.New(fiber.Config{
		BodyLimit:                    maxBodyBytes,
		DisablePreParseMultipartForm: true,
		Immutable:                    true,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) && fiberErr.Code < http.StatusInternalServerError {
				return responder.Fail(c, httpx.Failure{Status: http.StatusNotFound, Code: httpx.CodeNotFound})
			}
			logger.Error("unhandled request error", slog.String("request_id", httpx.RequestID(c)), slog.String("error", err.Error()))
			return responder.Fail(c, httpx.Failure{Status: http.StatusInternalServerError, Code: httpx.CodeInternal})
		},
	})
}

func healthHandler(pool *pgxpool.Pool, responder httpx.Responder) fiber.Handler {
	return func(c fiber.Ctx) error {
		if err := pool.Ping(c.Context()); err != nil {
			return responder.Fail(c, httpx.Failure{Status: http.StatusServiceUnavailable, Code: httpx.CodeServiceUnavailable})
		}
		return responder.OK(c, fiber.Map{"status": "ok"})
	}
}

func mailSender(cfg config.Config) mail.Sender {
	if !cfg.SMTP.IsConfigured() {
		return mail.OutboxOnlySender{}
	}
	return mail.NewSMTPSender(mail.SMTPConfig(cfg.SMTP))
}
