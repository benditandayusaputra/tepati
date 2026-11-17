//go:build testhooks

package testhooks

import (
	"net/http"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v3"
)

type pushSink struct {
	mu       sync.Mutex
	received map[string]int
}

func (r routes) receivePush(c fiber.Ctx) error {
	r.sink.mu.Lock()
	r.sink.received[strings.Clone(c.Params("id"))]++
	r.sink.mu.Unlock()
	return c.SendStatus(http.StatusCreated)
}

func (r routes) pushCount(c fiber.Ctx) error {
	r.sink.mu.Lock()
	defer r.sink.mu.Unlock()
	return c.JSON(fiber.Map{"count": r.sink.received[c.Params("id")]})
}
