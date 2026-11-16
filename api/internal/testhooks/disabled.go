//go:build !testhooks

package testhooks

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/clock"
)

type Hooks struct{}

func New() Hooks {
	return Hooks{}
}

func (Hooks) Clock() Clock {
	return clock.System{}
}

func (Hooks) Mount(*fiber.App, Deps) error {
	return nil
}
