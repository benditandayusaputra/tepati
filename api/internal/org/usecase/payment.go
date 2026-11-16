package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
)

const (
	emailPaymentMethodChanged = "payment_method_changed"
	paymentSettingsPath       = "/app/pengaturan/pembayaran"
)

type PaymentMethodInput struct {
	Kind          domain.PaymentMethodKind
	BankName      string
	AccountNumber string
	AccountHolder string
	QRISFileID    *uuid.UUID
	Note          string
}

func (s *Service) AddPaymentMethod(ctx context.Context, actor Actor, input PaymentMethodInput) (uuid.UUID, error) {
	if !actor.HasFreshStepUp {
		return uuid.Nil, domain.ErrStepUpRequired
	}
	normalized, fields := domain.NormalizePaymentMethod(domain.PaymentMethodInput{
		Kind: input.Kind, BankName: input.BankName, AccountNumber: input.AccountNumber,
		AccountHolder: input.AccountHolder, HasQRISImage: input.QRISFileID != nil, Note: input.Note,
	})
	if len(fields) > 0 {
		return uuid.Nil, domain.ValidationError{Fields: fields}
	}
	record := s.paymentRecord(normalized, input.QRISFileID)
	err := s.withPayingType(ctx, actor, func(repo Repository, organization Organization) error {
		if record.QRISFileID != nil {
			if err := ensureOwnFile(ctx, repo, actor.UserID, *record.QRISFileID, purposeQRIS); err != nil {
				return err
			}
		}
		record.OrgID = organization.ID
		if err := repo.AddPaymentMethod(ctx, record); err != nil {
			return fmt.Errorf("add payment method: %w", err)
		}
		return s.announcePaymentChange(ctx, repo, actor, organization, "PAYMENT_METHOD_ADDED", record.ID)
	})
	if err != nil {
		return uuid.Nil, err
	}
	s.Mail.Wake()
	return record.ID, nil
}

func (s *Service) paymentRecord(input domain.PaymentMethodInput, qrisFileID *uuid.UUID) PaymentMethodRecord {
	now := s.Clock.Now()
	record := PaymentMethodRecord{
		ID: s.IDs.NewID(), Kind: input.Kind, BankName: input.BankName, AccountHolder: input.AccountHolder,
		QRISFileID: qrisFileID, Note: input.Note, ChangedAt: now, CoolingUntil: domain.CoolingUntil(input.Kind, now),
	}
	if input.Kind == domain.PaymentBankTransfer {
		record.SealedAccount = s.Cipher.Seal(input.AccountNumber)
	}
	return record
}

func (s *Service) RemovePaymentMethod(ctx context.Context, actor Actor, methodID uuid.UUID) error {
	if !actor.HasFreshStepUp {
		return domain.ErrStepUpRequired
	}
	return s.withPayingType(ctx, actor, func(repo Repository, organization Organization) error {
		if err := repo.DeactivatePaymentMethod(ctx, organization.ID, methodID); err != nil {
			return err
		}
		return s.announcePaymentChange(ctx, repo, actor, organization, "PAYMENT_METHOD_REMOVED", methodID)
	})
}

func (s *Service) withPayingType(ctx context.Context, actor Actor, fn func(Repository, Organization) error) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		organization, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if organization.Type == domain.TypeStore {
			return domain.ErrTypeMismatch
		}
		return fn(repo, organization)
	})
}

func (s *Service) announcePaymentChange(ctx context.Context, repo Repository, actor Actor, organization Organization, action string, methodID uuid.UUID) error {
	owner, err := repo.OwnerContact(ctx, organization.ID)
	if err != nil {
		return fmt.Errorf("load owner contact: %w", err)
	}
	now := s.Clock.Now()
	email := Email{
		ID: s.IDs.NewID(), UserID: owner.UserID, To: owner.Email, Template: emailPaymentMethodChanged, At: now,
		Payload: map[string]string{
			"full_name": owner.FullName, "org_name": organization.Base.Name,
			"settings_url": s.AppBaseURL + paymentSettingsPath,
		},
	}
	if err := repo.EnqueueEmail(ctx, email); err != nil {
		return err
	}
	return repo.RecordAudit(ctx, AuditEntry{
		ID: s.IDs.NewID(), ActorID: actor.UserID, OrgID: organization.ID, Action: action,
		EntityType: "payment_method", EntityID: methodID, IP: actor.IP, At: now,
	})
}

type PaymentMethodView struct {
	ID                 uuid.UUID
	Kind               domain.PaymentMethodKind
	BankName           string
	AccountNumber      string
	MaskedAccount      string
	AccountHolder      string
	QRISFileID         *uuid.UUID
	Note               string
	ChangedAt          time.Time
	CoolingUntil       *time.Time
	IsCooling          bool
	HolderDiffersWarns bool
}

func (s *Service) PaymentMethods(ctx context.Context, actor Actor) ([]PaymentMethodView, error) {
	repo := s.Store.Reader()
	organization, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	owner, err := repo.OwnerContact(ctx, organization.ID)
	if err != nil {
		return nil, fmt.Errorf("load owner contact: %w", err)
	}
	records, err := repo.PaymentMethods(ctx, organization.ID)
	if err != nil {
		return nil, fmt.Errorf("list payment methods: %w", err)
	}
	views := make([]PaymentMethodView, 0, len(records))
	for _, record := range records {
		view, err := s.paymentView(record, organization.Base.Name, owner.FullName)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Service) paymentView(record PaymentMethodRecord, businessName, ownerName string) (PaymentMethodView, error) {
	view := PaymentMethodView{
		ID: record.ID, Kind: record.Kind, BankName: record.BankName, AccountHolder: record.AccountHolder,
		QRISFileID: record.QRISFileID, Note: record.Note, ChangedAt: record.ChangedAt, CoolingUntil: record.CoolingUntil,
		IsCooling: domain.IsCooling(record.CoolingUntil, s.Clock.Now()),
	}
	if record.Kind == domain.PaymentCash {
		return view, nil
	}
	view.HolderDiffersWarns = domain.HolderDiffersFromBusiness(record.AccountHolder, businessName, ownerName)
	if record.SealedAccount == nil {
		return view, nil
	}
	number, err := s.Cipher.Open(record.SealedAccount)
	if err != nil {
		return PaymentMethodView{}, fmt.Errorf("open account number: %w", err)
	}
	view.AccountNumber, view.MaskedAccount = number, domain.MaskAccountNumber(number)
	return view, nil
}

func (s *Service) Provinces(ctx context.Context) ([]Province, error) {
	return s.Store.Reader().Provinces(ctx)
}

func (s *Service) Cities(ctx context.Context, provinceCode string) ([]City, error) {
	return s.Store.Reader().Cities(ctx, provinceCode)
}

func (s *Service) Categories(ctx context.Context) ([]Category, error) {
	return s.Store.Reader().Categories(ctx)
}
