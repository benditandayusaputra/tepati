package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type summaryView struct {
	ID            uuid.UUID  `json:"id"`
	Number        string     `json:"number"`
	Status        string     `json:"status"`
	SubjectType   string     `json:"subject_type"`
	SubjectNumber string     `json:"subject_number"`
	Reason        string     `json:"reason"`
	PartnerName   string     `json:"partner_name"`
	MySide        string     `json:"my_side"`
	TurnSide      string     `json:"turn_side"`
	RespondBy     *time.Time `json:"respond_by"`
	CreatedAt     time.Time  `json:"created_at"`
	StoreTimezone string     `json:"store_timezone"`
}

func summaryViewOf(record usecase.Record, orgID uuid.UUID) summaryView {
	side, _ := record.Parties.SideOf(orgID)
	partner := record.Parties.StoreName
	if side == usecase.SideStore {
		partner = record.Parties.ConsignorName
	}
	return summaryView{
		ID: record.ID, Number: record.Number, Status: record.State.Status, SubjectType: record.SubjectType,
		SubjectNumber: record.SubjectNumber, Reason: record.Reason, PartnerName: partner, MySide: side,
		TurnSide: turnSideOf(record), RespondBy: record.RespondBy, CreatedAt: record.CreatedAt,
		StoreTimezone: httpx.ZoneName(record.Parties.StoreZone),
	}
}

func turnSideOf(record usecase.Record) string {
	turn := record.State.Turn()
	if turn == "" {
		return ""
	}
	return record.SideOf(turn)
}

type lineView struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Recorded int64  `json:"recorded"`
}

type subjectView struct {
	Type    string     `json:"type"`
	Number  string     `json:"number"`
	Link    string     `json:"link"`
	Measure string     `json:"measure"`
	Lines   []lineView `json:"lines"`
}

type roundView struct {
	Seq             int              `json:"seq"`
	Side            string           `json:"side"`
	Action          string           `json:"action"`
	Proposal        map[string]int64 `json:"proposal"`
	Note            string           `json:"note"`
	EvidenceFileIDs []uuid.UUID      `json:"evidence_file_ids"`
	At              time.Time        `json:"at"`
}

type allowedView struct {
	Accept   bool `json:"accept"`
	Propose  bool `json:"propose"`
	Maintain bool `json:"maintain"`
	Withdraw bool `json:"withdraw"`
}

type correctionView struct {
	Number   string         `json:"number"`
	Content  map[string]any `json:"content"`
	SealCode string         `json:"seal_code"`
	At       time.Time      `json:"at"`
}

type detailView struct {
	summaryView
	StoreName        string           `json:"store_name"`
	ConsignorName    string           `json:"consignor_name"`
	ClaimantSide     string           `json:"claimant_side"`
	Note             string           `json:"note"`
	Proposal         map[string]int64 `json:"proposal"`
	ProposedBySide   string           `json:"proposed_by_side"`
	IsBounded        bool             `json:"is_bounded"`
	EscalatedAt      *time.Time       `json:"escalated_at"`
	EscalationEndsAt *time.Time       `json:"escalation_ends_at"`
	ResolvedAt       *time.Time       `json:"resolved_at"`
	SealCode         string           `json:"seal_code"`
	Subject          subjectView      `json:"subject"`
	Rounds           []roundView      `json:"rounds"`
	Allowed          allowedView      `json:"allowed"`
	Correction       *correctionView  `json:"correction"`
}

func detailViewOf(detail usecase.Detail) detailView {
	record := detail.Record
	view := detailView{
		summaryView: summaryViewOf(record, record.Parties.OrgOf(detail.MySide)), StoreName: record.Parties.StoreName,
		ConsignorName: record.Parties.ConsignorName, ClaimantSide: record.ClaimantSide, Note: record.Note, Proposal: record.Proposal,
		ProposedBySide: record.ProposedBySide, IsBounded: record.State.IsLastBounded, EscalatedAt: record.EscalatedAt,
		EscalationEndsAt: detail.EscalationEndsAt, ResolvedAt: record.ResolvedAt, SealCode: record.SealCode,
		Subject: subjectViewOf(record.SubjectType, detail.Subject), Rounds: make([]roundView, 0, len(detail.Rounds)),
		Allowed: allowedView(detail.Allowed),
	}
	for _, round := range detail.Rounds {
		view.Rounds = append(view.Rounds, roundView{
			Seq: round.Seq, Side: round.Side, Action: string(round.Action), Proposal: round.Proposal, Note: round.Note,
			EvidenceFileIDs: round.EvidenceFileIDs, At: round.At,
		})
	}
	if detail.Correction != nil {
		view.Correction = &correctionView{
			Number: detail.Correction.Number, Content: detail.Correction.Content, SealCode: detail.Correction.SealCode, At: detail.Correction.At,
		}
	}
	return view
}

func subjectViewOf(subjectType string, description usecase.Description) subjectView {
	lines := make([]lineView, 0, len(description.Lines))
	for _, line := range description.Lines {
		lines = append(lines, lineView(line))
	}
	return subjectView{Type: subjectType, Number: description.Number, Link: description.Link, Measure: description.Measure, Lines: lines}
}
