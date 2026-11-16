package logging

import (
	"io"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type Clock interface {
	Now() time.Time
}

func New(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func AccessLog(logger *slog.Logger, clock Clock) fiber.Handler {
	return func(c fiber.Ctx) error {
		started := clock.Now()
		err := c.Next()
		logger.Info("request",
			slog.String("request_id", httpx.RequestID(c)),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", c.Response().StatusCode()),
			slog.Int64("duration_ms", clock.Now().Sub(started).Milliseconds()),
		)
		return err
	}
}
