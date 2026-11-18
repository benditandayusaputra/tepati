package main

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	notifyhttp "github.com/benditandayusaputra/tepati/api/internal/notify/adapter/http"
	notifypush "github.com/benditandayusaputra/tepati/api/internal/notify/adapter/push"
	notifystore "github.com/benditandayusaputra/tepati/api/internal/notify/adapter/store"
	notifyusecase "github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/webpush"
	reporthttp "github.com/benditandayusaputra/tepati/api/internal/report/adapter/http"
	reportstore "github.com/benditandayusaputra/tepati/api/internal/report/adapter/store"
	reportusecase "github.com/benditandayusaputra/tepati/api/internal/report/usecase"
	taskhttp "github.com/benditandayusaputra/tepati/api/internal/task/adapter/http"
	taskstore "github.com/benditandayusaputra/tepati/api/internal/task/adapter/store"
	taskusecase "github.com/benditandayusaputra/tepati/api/internal/task/usecase"
)

type inboxDeps struct {
	auth *authhttp.Handler
	hub  *notify.Hub
}

func registerInbox(app *fiber.App, k kit, deps inboxDeps) error {
	notifications := &notifyusecase.Service{Repository: notifystore.New(k.pool), Clock: k.clock}
	notifyhttp.NewHandler(notifyhttp.Dependencies{
		Service: notifications, Hub: deps.hub, Auth: deps.auth, Responder: k.responder, Logger: k.logger,
	}).Register(app)
	tasks := &taskusecase.Service{Repository: taskstore.New(k.pool), Clock: k.clock}
	taskhttp.NewHandler(tasks, deps.auth, k.responder, k.logger).Register(app)
	reports := &reportusecase.Service{Repository: reportstore.New(k.pool), Clock: k.clock}
	reporthttp.NewHandler(reporthttp.Dependencies{Service: reports, Auth: deps.auth, Responder: k.responder, Logger: k.logger}).Register(app)
	return registerPush(app, k, deps)
}

func registerPush(app *fiber.App, k kit, deps inboxDeps) error {
	keys, err := webpush.DeriveKeys(k.cfg.PasswordPepper)
	if err != nil {
		return err
	}
	pushes := &notifyusecase.PushService{
		Repository: notifystore.New(k.pool), Pusher: notifypush.Sender{Client: webpush.NewSender(keys, k.cfg.AppBaseURL)},
		Clock: k.clock, IDs: k.ids, AllowLoopback: k.cfg.Environment == config.Test,
	}
	notifyhttp.NewPushHandler(pushes, deps.auth, k.responder, k.logger).Register(app)
	deps.hub.Observe(func(ctx context.Context, userID uuid.UUID) {
		if err := pushes.Dispatch(ctx, userID); err != nil {
			k.logger.Error("dispatch push", slog.String("error", err.Error()))
		}
	})
	return nil
}
