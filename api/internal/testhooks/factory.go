//go:build testhooks

package testhooks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail/maildb"
)

const defaultFactoryPassword = "kata-sandi-uji-tepati"

type userRequest struct {
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	IsVerified bool   `json:"is_verified"`
}

type userResponse struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r routes) createUser(c fiber.Ctx) error {
	request := userRequest{}
	if len(c.Body()) > 0 {
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
	}
	id := r.deps.IDs.NewID()
	created := fillDefaults(request, id)
	now := r.clock.Now()
	err := pgx.BeginFunc(c.Context(), r.deps.Pool, func(tx pgx.Tx) error {
		return insertUser(c, authdb.New(tx), factoryUser{
			id: id, profile: created, isVerified: request.IsVerified, at: now, hash: r.deps.Hasher.Hash(created.Password),
		})
	})
	if err != nil {
		return fmt.Errorf("factory user: %w", err)
	}
	return c.JSON(created)
}

func fillDefaults(request userRequest, id uuid.UUID) userResponse {
	created := userResponse{ID: id.String(), FullName: request.FullName, Email: strings.ToLower(request.Email), Password: request.Password}
	if created.FullName == "" {
		created.FullName = "Pengguna Uji"
	}
	if created.Email == "" {
		created.Email = "uji-" + id.String() + "@contoh.id"
	}
	if created.Password == "" {
		created.Password = defaultFactoryPassword
	}
	return created
}

type factoryUser struct {
	id         uuid.UUID
	profile    userResponse
	isVerified bool
	at         time.Time
	hash       string
}

func insertUser(c fiber.Ctx, queries *authdb.Queries, user factoryUser) error {
	err := queries.CreateUser(c.Context(), authdb.CreateUserParams{
		ID: user.id, Email: user.profile.Email, PasswordHash: user.hash, FullName: user.profile.FullName,
		Whatsapp: "6281234567890", AgeConfirmedAt: user.at, PrivacyAcceptedAt: user.at, CreatedAt: user.at,
	})
	if err != nil || !user.isVerified {
		return err
	}
	return queries.MarkEmailVerified(c.Context(), authdb.MarkEmailVerifiedParams{ID: user.id, VerifiedAt: &user.at})
}

type mailResponse struct {
	Template  string            `json:"template"`
	Payload   map[string]string `json:"payload"`
	CreatedAt time.Time         `json:"created_at"`
}

func (r routes) mailbox(c fiber.Ctx) error {
	rows, err := maildb.New(r.deps.Pool).ListEmailsTo(c.Context(), strings.ToLower(c.Query("to")))
	if err != nil {
		return fmt.Errorf("list mailbox: %w", err)
	}
	messages := make([]mailResponse, 0, len(rows))
	for _, row := range rows {
		message := mailResponse{Template: row.Template, CreatedAt: row.CreatedAt}
		if err := json.Unmarshal(row.Payload, &message.Payload); err != nil {
			return fmt.Errorf("decode mailbox payload: %w", err)
		}
		messages = append(messages, message)
	}
	return c.JSON(messages)
}
