package domain

import (
	"errors"
	"testing"
)

func open() State {
	return State{Status: StatusOpen, ClaimantProposals: 1, LastProposalBy: RoleClaimant, IsLastBounded: true}
}

func countered() State {
	return State{Status: StatusCountered, ClaimantProposals: 1, RespondentProposals: 1, LastProposalBy: RoleRespondent, IsLastBounded: true}
}

func escalated() State {
	return State{Status: StatusEscalated, ClaimantProposals: 1, LastProposalBy: RoleClaimant}
}

func TestBR_DSP_15_ValidTransitionsOfSection15_4(t *testing.T) {
	valueOpen := open()
	valueOpen.IsLastBounded = false
	exhaustedCounter := countered()
	exhaustedCounter.ClaimantProposals = MaxProposalsPerSide
	exhaustedOpen := open()
	exhaustedOpen.RespondentProposals = MaxProposalsPerSide
	cases := []struct {
		name string
		from State
		move Move
		want string
	}{
		{"tertanggap menerima usulan", open(), Move{Action: ActionAccept, By: RoleRespondent}, StatusAccepted},
		{"tertanggap mengajukan usulan lain", open(), Move{Action: ActionPropose, By: RoleRespondent}, StatusCountered},
		{"penyanggah menerima usulan lain", countered(), Move{Action: ActionAccept, By: RoleClaimant}, StatusAccepted},
		{"penyanggah mengajukan usulan baru", countered(), Move{Action: ActionPropose, By: RoleClaimant}, StatusOpen},
		{"tertanggap mempertahankan catatan", open(), Move{Action: ActionMaintain, By: RoleRespondent}, StatusEscalated},
		{"putaran tertanggap habis", exhaustedOpen, Move{Action: ActionPropose, By: RoleRespondent}, StatusEscalated},
		{"putaran penyanggah habis", exhaustedCounter, Move{Action: ActionPropose, By: RoleClaimant}, StatusEscalated},
		{"diam 72 jam dan usulan berbatas", open(), Move{Action: ActionSilence, By: RoleSystem}, StatusDeemed},
		{"diam 72 jam dan usulan berjenis nilai", valueOpen, Move{Action: ActionSilence, By: RoleSystem}, StatusEscalated},
		{"penyanggah diam 72 jam", countered(), Move{Action: ActionSilence, By: RoleSystem}, StatusDeemed},
		{"penyanggah menarik saat terbuka", open(), Move{Action: ActionWithdraw, By: RoleClaimant}, StatusWithdrawn},
		{"penyanggah menarik saat ditawar", countered(), Move{Action: ActionWithdraw, By: RoleClaimant}, StatusWithdrawn},
		{"Hitung Sisa baru menggantikan", open(), Move{Action: ActionSupersede, By: RoleSystem}, StatusSuperseded},
		{"kedua pihak sepakat saat eskalasi", escalated(), Move{Action: ActionAccept, By: RoleRespondent}, StatusAccepted},
		{"Hitung Bersama selesai", escalated(), Move{Action: ActionJointCount, By: RoleSystem}, StatusJointCount},
		{"14 hari tanpa kesepakatan", escalated(), Move{Action: ActionEscalationExpired, By: RoleSystem}, StatusUnresolved},
		{"penyanggah menarik saat eskalasi", escalated(), Move{Action: ActionWithdraw, By: RoleClaimant}, StatusWithdrawn},
		{"usulan baru saat eskalasi tetap eskalasi", escalated(), Move{Action: ActionPropose, By: RoleRespondent}, StatusEscalated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Next(tc.from, tc.move)
			if err != nil || got.Status != tc.want {
				t.Fatalf("Next = %s, %v, want %s", got.Status, err, tc.want)
			}
		})
	}
}

func TestBR_DSP_15_InvalidTransitionsAreRejected(t *testing.T) {
	cases := []struct {
		name string
		from State
		move Move
		want error
	}{
		{"penyanggah tidak menanggapi usulannya sendiri", open(), Move{Action: ActionAccept, By: RoleClaimant}, ErrNotYourTurn},
		{"tertanggap tidak menjawab saat giliran penyanggah", countered(), Move{Action: ActionPropose, By: RoleRespondent}, ErrNotYourTurn},
		{"penyanggah tidak mempertahankan catatan", countered(), Move{Action: ActionMaintain, By: RoleClaimant}, ErrTransition},
		{"tertanggap tidak bisa menarik", open(), Move{Action: ActionWithdraw, By: RoleRespondent}, ErrNotYourTurn},
		{"diam tidak berlaku saat eskalasi", escalated(), Move{Action: ActionSilence, By: RoleSystem}, ErrTransition},
		{"eskalasi lewat hanya dari eskalasi", open(), Move{Action: ActionEscalationExpired, By: RoleSystem}, ErrTransition},
		{"penggantian hanya dari terbuka", countered(), Move{Action: ActionSupersede, By: RoleSystem}, ErrTransition},
		{"Hitung Bersama hanya saat eskalasi", open(), Move{Action: ActionJointCount, By: RoleSystem}, ErrTransition},
		{"pengguna tidak memicu aturan waktu", open(), Move{Action: ActionSilence, By: RoleRespondent}, ErrTransition},
		{"pengusul tidak menerima usulannya saat eskalasi", escalated(), Move{Action: ActionAccept, By: RoleClaimant}, ErrNotYourTurn},
		{"mempertahankan catatan tidak ada saat eskalasi", escalated(), Move{Action: ActionMaintain, By: RoleRespondent}, ErrTransition},
		{"sanggahan selesai tidak bisa berubah", State{Status: StatusAccepted}, Move{Action: ActionWithdraw, By: RoleClaimant}, ErrTransition},
		{"sanggahan ditarik tidak bisa berubah", State{Status: StatusWithdrawn}, Move{Action: ActionAccept, By: RoleRespondent}, ErrTransition},
		{"sanggahan tidak selesai tidak bisa berubah", State{Status: StatusUnresolved}, Move{Action: ActionPropose, By: RoleClaimant}, ErrTransition},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Next(tc.from, tc.move)
			if !errors.Is(err, tc.want) || got.Status != tc.from.Status {
				t.Fatalf("Next = %s, %v, want %v and unchanged", got.Status, err, tc.want)
			}
		})
	}
}

func TestBR_DSP_04_TwoProposalsPerSideThenEscalated(t *testing.T) {
	state := open()
	moves := []Move{
		{Action: ActionPropose, By: RoleRespondent, IsBounded: true},
		{Action: ActionPropose, By: RoleClaimant, IsBounded: true},
		{Action: ActionPropose, By: RoleRespondent, IsBounded: true},
		{Action: ActionPropose, By: RoleClaimant, IsBounded: true},
	}
	want := []string{StatusCountered, StatusOpen, StatusCountered, StatusEscalated}
	for index, move := range moves {
		var err error
		if state, err = Next(state, move); err != nil || state.Status != want[index] {
			t.Fatalf("move %d = %s, %v, want %s", index, state.Status, err, want[index])
		}
	}
}

func TestBR_DSP_05_SilenceFollowsKindOfLastProposal(t *testing.T) {
	valueCounter := countered()
	valueCounter.IsLastBounded = false
	got, err := Next(valueCounter, Move{Action: ActionSilence, By: RoleSystem})
	if err != nil || got.Status != StatusEscalated {
		t.Fatalf("value counter silence = %s, %v", got.Status, err)
	}
	if !(State{Status: StatusDeemed}).IsResolvedWithChange() || (State{Status: StatusWithdrawn}).IsResolvedWithChange() {
		t.Fatal("resolved with change classification wrong")
	}
}
