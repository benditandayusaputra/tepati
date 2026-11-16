package http

import (
	"crypto/ed25519"
	"encoding/base64"
	"sort"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type sealKeyView struct {
	KeyID     string `json:"key_id"`
	Algorithm string `json:"algorithm"`
	PublicKey string `json:"public_key"`
}

func RegisterSealKeys(router fiber.Router, responder httpx.Responder, keys map[string]ed25519.PublicKey) {
	views := make([]sealKeyView, 0, len(keys))
	for keyID, key := range keys {
		views = append(views, sealKeyView{KeyID: keyID, Algorithm: "Ed25519", PublicKey: base64.StdEncoding.EncodeToString(key)})
	}
	sort.Slice(views, func(i, j int) bool { return views[i].KeyID < views[j].KeyID })
	router.Get("/public/seal-keys", func(c fiber.Ctx) error {
		return responder.OK(c, views)
	})
}
