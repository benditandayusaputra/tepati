package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/demo"
	systemclock "github.com/benditandayusaputra/tepati/api/internal/platform/clock"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail"
)

const demoCommand = "demo"

var errDemoResetDisabled = errors.New("DEMO_RESET_ALLOWED harus true untuk menyetel ulang data demo")

func isDemoCommand(args []string) bool {
	return len(args) > 1 && args[1] == demoCommand
}

func runDemo(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, logger *slog.Logger) error {
	if !cfg.CanResetDemo {
		return errDemoResetDisabled
	}
	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	if err := demo.Reset(ctx, pool); err != nil {
		return err
	}
	today := systemclock.System{}.Now()
	clock := demo.NewClock(today)
	renderer, err := mail.NewRenderer()
	if err != nil {
		return err
	}
	responder := httpx.Responder{Clock: clock}
	parts := kitParts{
		clock: clock, ids: idgen.UUIDv7{}, responder: responder, logger: logger,
		mail: mail.NewWorker(pool, mail.OutboxOnlySender{}, renderer, clock, logger),
	}
	kit, err := newKit(cfg, pool, parts)
	if err != nil {
		return err
	}
	modules, err := registerModules(newApp(responder, logger), kit)
	if err != nil {
		return err
	}
	logger.Info("seeding demo data", slog.Time("today", today))
	return demo.Seed(ctx, demo.Seeding{
		Pool: pool, Clock: clock, Hasher: newHasher(cfg), Today: today,
		Services: demo.Services{
			Drops: modules.drops, Counts: modules.counts, Settlements: modules.settlements, Ledger: modules.ledger,
			Jastip: modules.jastip, Disputes: modules.consigned.disputes, Deliveries: modules.deliveries, Schedule: modules.schedule,
			Proposals: modules.consigned.proposals, Files: modules.files,
		},
	})
}
