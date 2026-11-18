package usecase

import (
	"context"
	"encoding/base32"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	orgTypeJastiper = "JASTIPER"
	codeLength      = 8
	sessionLink     = "/app/jastip/sesi/"
)

var (
	ErrNotJastiper = kernel.Rule("JASTIPER_ONLY")
	codeEncoding   = base32.StdEncoding.WithPadding(base32.NoPadding)
)

type Service struct {
	Store     Store
	Journal   Journal
	Publisher TermsPublisher
	Clock     Clock
	IDs       IDGenerator
}

type Actor struct {
	UserID uuid.UUID
}

type SessionInput struct {
	domain.SessionInput
	Description     string
	ApprovalMinutes int
}

func (s *Service) CreateSession(ctx context.Context, actor Actor, input SessionInput) (uuid.UUID, error) {
	if fields := domain.ValidateSession(input.SessionInput, s.Clock.Now()); len(fields) > 0 {
		return uuid.Nil, kernel.ValidationError{Fields: fields}
	}
	sessionID := s.IDs.NewID()
	return sessionID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		org, err := s.ownJastiper(ctx, repo, actor)
		if err != nil {
			return err
		}
		base := Session{ID: sessionID, JastiperID: org.ID, Code: sessionCode(sessionID), Zone: org.Zone, Status: domain.SessionDraft, CreatedAt: s.Clock.Now()}
		return repo.InsertSession(ctx, draftSession(base, input))
	})
}

func sessionCode(id uuid.UUID) string {
	return codeEncoding.EncodeToString(id[len(id)-codeLength:])[:codeLength]
}

func (s *Service) ownJastiper(ctx context.Context, repo Repository, actor Actor) (Organization, error) {
	org, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Organization{}, err
	}
	if org.Type != orgTypeJastiper {
		return Organization{}, ErrNotJastiper
	}
	return org, nil
}

func (s *Service) ownSession(ctx context.Context, repo Repository, actor Actor, sessionID uuid.UUID) (Session, error) {
	org, err := s.ownJastiper(ctx, repo, actor)
	if err != nil {
		return Session{}, err
	}
	session, err := repo.LockSession(ctx, sessionID)
	if err != nil {
		return Session{}, err
	}
	if session.JastiperID != org.ID {
		return Session{}, kernel.ErrNotFound
	}
	return session, nil
}

func (s *Service) AddItem(ctx context.Context, actor Actor, item Item) (uuid.UUID, error) {
	if err := validItem(item); err != nil {
		return uuid.Nil, err
	}
	item.ID = s.IDs.NewID()
	return item.ID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, actor, item.SessionID)
		if err != nil {
			return err
		}
		if session.Status != domain.SessionDraft && session.Status != domain.SessionOpen {
			return domain.ErrSessionNotOpen
		}
		item.CreatedAt = s.Clock.Now()
		return repo.InsertItem(ctx, withBuyerLimit(item))
	})
}

func (s *Service) Open(ctx context.Context, signer Signer, sessionID uuid.UUID) error {
	if !signer.IsVerified {
		return ErrEmailNotVerified
	}
	if !signer.HasFreshStepUp {
		return ErrStepUpRequired
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		session, err := s.ownSession(ctx, repo, Actor{UserID: signer.UserID}, sessionID)
		if err != nil {
			return err
		}
		items, err := s.openableItems(ctx, repo, session)
		if err != nil {
			return err
		}
		documentID, err := s.Publisher.PublishTerms(ctx, termsOf(signer, session, items))
		if err != nil {
			return err
		}
		if err := repo.OpenSession(ctx, sessionID, documentID, s.Clock.Now()); err != nil {
			return err
		}
		return s.schedulePhases(ctx, repo, session)
	})
}

func (s *Service) openableItems(ctx context.Context, repo Repository, session Session) ([]Item, error) {
	items, err := repo.Items(ctx, session.ID)
	if err != nil {
		return nil, err
	}
	if session.Status != domain.SessionDraft || len(items) == 0 {
		return nil, domain.ErrSessionNotOpen
	}
	if fields := domain.ValidateSession(sessionInputOf(session), s.Clock.Now()); len(fields) > 0 {
		return nil, kernel.ValidationError{Fields: fields}
	}
	return items, nil
}

var (
	ErrEmailNotVerified = kernel.Rule("EMAIL_NOT_VERIFIED")
	ErrStepUpRequired   = kernel.Rule("STEP_UP_REQUIRED")
)

func termsOf(signer Signer, session Session, items []Item) TermsRequest {
	catalog := make([]string, 0, len(items))
	for _, item := range items {
		catalog = append(catalog, item.Name+" perkiraan "+kernel.FormatRupiah(item.Estimate))
	}
	return TermsRequest{
		Signer: signer, OrgID: session.JastiperID, SessionID: session.ID, Title: "Syarat Sesi " + session.Title,
		Summary: []string{
			"Batas pesan " + localLabel(session.OrderDeadline, session.Zone),
			"Belanja " + localLabel(session.ShopStart, session.Zone) + " sampai " + localLabel(session.ShopEnd, session.Zone),
			"Upah jasa " + feeLabel(session.Terms),
			"Kuota " + itoa(session.OrderQuota) + " pesanan",
			"Pengembalian dana wajib dalam 48 jam sejak timbul",
		},
		Sections: [][2]string{
			{"Katalog", strings.Join(catalog, ". ")},
			{"Barang terlarang", "Narkotika, obat keras, minuman beralkohol, rokok, senjata, satwa dilindungi, barang palsu, uang, logam mulia, dokumen identitas, dan barang digital tidak dilayani."},
			{"Pembatalan", "Tidak ada potongan pembatalan sebelum belanja dimulai. Pengembalian dana penuh dalam 48 jam."},
		},
	}
}

type Dashboard struct {
	Limit    int64
	Held     int64
	IsFrozen bool
	Sessions []Session
}

func (s *Service) Dashboard(ctx context.Context, actor Actor) (Dashboard, error) {
	repo := s.Store.Reader()
	org, err := s.ownJastiper(ctx, repo, actor)
	if err != nil {
		return Dashboard{}, err
	}
	standing, err := repo.Standing(ctx, org.ID)
	if err != nil {
		return Dashboard{}, err
	}
	held, err := repo.HeldFunds(ctx, org.ID)
	if err != nil {
		return Dashboard{}, err
	}
	sessions, err := repo.SessionsOf(ctx, org.ID)
	return Dashboard{Limit: domain.TrustLimit(standing.Tier), Held: held, IsFrozen: standing.FrozenAt != nil, Sessions: sessions}, err
}

type PublicSession struct {
	Session    Session
	Items      []Item
	Limit      int64
	Held       int64
	IsFrozen   bool
	OrdersLeft int
	UnitsLeft  int
	IsOpen     bool
	Actions    domain.SessionActions
}

func (s *Service) Public(ctx context.Context, code string) (PublicSession, error) {
	repo := s.Store.Reader()
	session, err := repo.SessionByCode(ctx, code)
	if err != nil || session.Status == domain.SessionDraft {
		return PublicSession{}, firstError(err, kernel.ErrNotFound)
	}
	return s.publicOf(ctx, repo, session)
}

func (s *Service) publicOf(ctx context.Context, repo Repository, session Session) (PublicSession, error) {
	items, err := repo.Items(ctx, session.ID)
	if err != nil {
		return PublicSession{}, err
	}
	standing, err := repo.Standing(ctx, session.JastiperID)
	if err != nil {
		return PublicSession{}, err
	}
	held, err := repo.HeldFunds(ctx, session.JastiperID)
	if err != nil {
		return PublicSession{}, err
	}
	orders, units, err := repo.QuotaUsage(ctx, session.ID)
	view := PublicSession{
		Session: session, Items: items, Limit: domain.TrustLimit(standing.Tier), Held: held, IsFrozen: standing.FrozenAt != nil,
		OrdersLeft: max(session.OrderQuota-orders, 0), UnitsLeft: max(session.UnitQuota-units, 0),
	}
	isAccepting := session.Status == domain.SessionOpen && s.Clock.Now().Before(session.OrderDeadline)
	view.IsOpen = isAccepting && !view.IsFrozen && view.OrdersLeft > 0 && view.UnitsLeft > 0
	return view, err
}

func (s *Service) SessionDetail(ctx context.Context, actor Actor, sessionID uuid.UUID) (PublicSession, []OrderSummary, error) {
	repo := s.Store.Reader()
	session, err := s.readSession(ctx, repo, actor, sessionID)
	if err != nil {
		return PublicSession{}, nil, err
	}
	view, err := s.publicOf(ctx, repo, session)
	if err != nil {
		return PublicSession{}, nil, err
	}
	hasPurchases, err := repo.SessionHasPurchases(ctx, sessionID)
	if err != nil {
		return PublicSession{}, nil, err
	}
	view.Actions = domain.ActionsOf(sessionFactsOf(session, s.Clock.Now(), hasPurchases))
	orders, err := repo.OrdersOfSession(ctx, sessionID)
	return view, orders, err
}

func (s *Service) readSession(ctx context.Context, repo Repository, actor Actor, sessionID uuid.UUID) (Session, error) {
	org, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Session{}, err
	}
	session, err := repo.Session(ctx, sessionID)
	if err != nil || session.JastiperID != org.ID {
		return Session{}, firstError(err, kernel.ErrNotFound)
	}
	return session, nil
}

func firstError(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

func localLabel(at time.Time, zone *time.Location) string {
	return at.In(zone).Format("02/01/2006 15.04")
}
