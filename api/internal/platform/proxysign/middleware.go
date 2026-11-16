package proxysign

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

const clientIPKey = "client_ip"

var unsignedPrefixes = []string{"/health", "/__test/"}

func Middleware(verifier *Verifier, responder httpx.Responder) fiber.Handler {
	return func(c fiber.Ctx) error {
		if isUnsigned(c.Path()) {
			c.Locals(clientIPKey, c.IP())
			return c.Next()
		}
		request := Request{
			Method:        c.Method(),
			PathWithQuery: c.OriginalURL(),
			Timestamp:     c.Get(HeaderTimestamp),
			Nonce:         c.Get(HeaderNonce),
			ClientIP:      c.Get(HeaderClientIP),
			Body:          c.Body(),
		}
		if err := verifier.Verify(request, c.Get(HeaderSignature)); err != nil {
			return responder.Fail(c, httpx.Failure{Status: http.StatusUnauthorized, Code: httpx.CodeForbidden})
		}
		c.Locals(clientIPKey, request.ClientIP)
		return c.Next()
	}
}

func ClientIP(c fiber.Ctx) string {
	clientIP, _ := c.Locals(clientIPKey).(string)
	return clientIP
}

func isUnsigned(path string) bool {
	for _, prefix := range unsignedPrefixes {
		if path == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
