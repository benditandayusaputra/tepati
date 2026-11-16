package main

import (
	"github.com/gofiber/fiber/v3"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	notifyhttp "github.com/benditandayusaputra/tepati/api/internal/notify/adapter/http"
	notifystore "github.com/benditandayusaputra/tepati/api/internal/notify/adapter/store"
	notifyusecase "github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	taskhttp "github.com/benditandayusaputra/tepati/api/internal/task/adapter/http"
	taskstore "github.com/benditandayusaputra/tepati/api/internal/task/adapter/store"
	taskusecase "github.com/benditandayusaputra/tepati/api/internal/task/usecase"
)

type inboxDeps struct {
	auth *authhttp.Handler
	hub  *notify.Hub
}

func registerInbox(app *fiber.App, k kit, deps inboxDeps) {
	notifications := &notifyusecase.Service{Repository: notifystore.New(k.pool), Clock: k.clock}
	notifyhttp.NewHandler(notifyhttp.Dependencies{
		Service: notifications, Hub: deps.hub, Auth: deps.auth, Responder: k.responder, Logger: k.logger,
	}).Register(app)
	tasks := &taskusecase.Service{Repository: taskstore.New(k.pool), Clock: k.clock}
	taskhttp.NewHandler(tasks, deps.auth, k.responder, k.logger).Register(app)
}
