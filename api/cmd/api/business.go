package main

import (
	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	documenthttp "github.com/benditandayusaputra/tepati/api/internal/document/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/document/adapter/pdfrender"
	documentstore "github.com/benditandayusaputra/tepati/api/internal/document/adapter/store"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	schedulehttp "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/http"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

func newScheduleModule(k kit, auth *authhttp.Handler) (*scheduleusecase.Service, *schedulehttp.Handler) {
	service := &scheduleusecase.Service{Store: schedulestore.New(k.pool, k.sealWriter), Clock: k.clock, IDs: k.ids}
	return service, schedulehttp.NewHandler(service, auth, k.responder, k.logger)
}

func newDocumentModule(k kit, auth *authhttp.Handler) (*documentusecase.Service, *documenthttp.Handler, error) {
	store, err := documentstore.New(k.pool, k.sealWriter, k.storage)
	if err != nil {
		return nil, nil, err
	}
	service := &documentusecase.Service{
		Store: store, Clock: k.clock, IDs: k.ids, Random: random.Source{}, Hasher: documentstore.CanonicalHasher{},
		Renderer: pdfrender.Renderer{}, Seals: k.sealChecker, AppBaseURL: k.cfg.AppBaseURL,
	}
	return service, documenthttp.NewHandler(service, auth, k.responder, k.logger), nil
}
