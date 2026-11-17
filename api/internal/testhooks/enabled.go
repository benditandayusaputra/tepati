//go:build testhooks

package testhooks

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/clock"
	"github.com/benditandayusaputra/tepati/api/internal/platform/config"
)

var ErrNotTestEnvironment = errors.New("testhooks build requires APP_ENV=test")

type ShiftClock struct {
	base   clock.System
	mu     sync.RWMutex
	offset time.Duration
}

func (s *ShiftClock) Now() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.base.Now().Add(s.offset)
}

func (s *ShiftClock) Advance(by time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offset += by
}

func (s *ShiftClock) Set(at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offset = at.Sub(s.base.Now())
}

type Hooks struct {
	clock *ShiftClock
}

func New() Hooks {
	return Hooks{clock: &ShiftClock{}}
}

func (h Hooks) Clock() Clock {
	return h.clock
}

func (h Hooks) Mount(app *fiber.App, deps Deps) error {
	if deps.Environment != config.Test {
		return ErrNotTestEnvironment
	}
	routes := routes{clock: h.clock, deps: deps, sink: &pushSink{received: map[string]int{}}}
	group := app.Group("/__test", onlyLoopback)
	group.Get("/clock", routes.readClock)
	group.Post("/clock", routes.moveClock)
	group.Post("/factory/user", routes.createUser)
	group.Post("/factory/organization", routes.createOrganization)
	group.Post("/factory/partnership", routes.createPartnership)
	group.Post("/factory/document", routes.createDocument)
	group.Post("/factory/listing", routes.createListing)
	group.Post("/factory/product", routes.createProduct)
	group.Post("/factory/terms", routes.createTerms)
	group.Post("/factory/store-hours", routes.createStoreHours)
	group.Post("/factory/stock", routes.createStock)
	group.Post("/factory/count", routes.createCount)
	group.Post("/push-sink/:id", routes.receivePush)
	group.Get("/push-sink/:id", routes.pushCount)
	group.Get("/mailbox", routes.mailbox)
	return nil
}

func onlyLoopback(c fiber.Ctx) error {
	if ip := net.ParseIP(c.IP()); ip == nil || !ip.IsLoopback() {
		return c.SendStatus(http.StatusNotFound)
	}
	return c.Next()
}

type routes struct {
	clock *ShiftClock
	deps  Deps
	sink  *pushSink
}

type clockRequest struct {
	Advance string     `json:"advance"`
	Set     *time.Time `json:"set"`
}

func (r routes) readClock(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"now": r.clock.Now()})
}

func (r routes) moveClock(c fiber.Ctx) error {
	var request clockRequest
	if err := c.Bind().JSON(&request); err != nil {
		return fmt.Errorf("decode clock request: %w", err)
	}
	if request.Set != nil {
		r.clock.Set(*request.Set)
	}
	if request.Advance != "" {
		by, err := time.ParseDuration(request.Advance)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		r.clock.Advance(by)
	}
	if r.deps.Deadlines != nil {
		if _, err := r.deps.Deadlines.RunDue(c.Context()); err != nil {
			return fmt.Errorf("run due deadlines: %w", err)
		}
	}
	return r.readClock(c)
}
