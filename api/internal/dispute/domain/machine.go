package domain

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusOpen       = "OPEN"
	StatusCountered  = "COUNTERED"
	StatusEscalated  = "ESCALATED"
	StatusAccepted   = "RESOLVED_ACCEPTED"
	StatusDeemed     = "RESOLVED_DEEMED"
	StatusSuperseded = "RESOLVED_SUPERSEDED"
	StatusJointCount = "RESOLVED_JOINT_COUNT"
	StatusUnresolved = "CLOSED_UNRESOLVED"
	StatusWithdrawn  = "WITHDRAWN"

	RoleClaimant   Role = "CLAIMANT"
	RoleRespondent Role = "RESPONDENT"
	RoleSystem     Role = "SYSTEM"

	ActionPropose           Action = "PROPOSE"
	ActionAccept            Action = "ACCEPT"
	ActionMaintain          Action = "MAINTAIN"
	ActionWithdraw          Action = "WITHDRAW"
	ActionSilence           Action = "SILENCE"
	ActionEscalationExpired Action = "ESCALATION_EXPIRED"
	ActionSupersede         Action = "SUPERSEDE"
	ActionJointCount        Action = "JOINT_COUNT"

	MaxProposalsPerSide = 2
	RespondWindow       = 72 * time.Hour
	EscalationWindow    = 14 * 24 * time.Hour
)

var (
	ErrTransition  = kernel.Rule("DISPUTE_NOT_ALLOWED")
	ErrNotYourTurn = kernel.Rule("NOT_YOUR_TURN")
)

type (
	Role   string
	Action string
)

type State struct {
	Status              string
	ClaimantProposals   int
	RespondentProposals int
	LastProposalBy      Role
	IsLastBounded       bool
}

type Move struct {
	Action    Action
	By        Role
	IsBounded bool
}

func (s State) IsActive() bool {
	return s.Status == StatusOpen || s.Status == StatusCountered || s.Status == StatusEscalated
}

func (s State) IsResolvedWithChange() bool {
	return s.Status == StatusAccepted || s.Status == StatusDeemed || s.Status == StatusJointCount
}

func (s State) Turn() Role {
	switch s.Status {
	case StatusOpen:
		return RoleRespondent
	case StatusCountered:
		return RoleClaimant
	default:
		return ""
	}
}

func Next(state State, move Move) (State, error) {
	if !state.IsActive() {
		return state, ErrTransition
	}
	if handler, found := systemMoves[move.Action]; found {
		return handler(state, move)
	}
	if move.Action == ActionWithdraw {
		return withdraw(state, move)
	}
	if state.Status == StatusEscalated {
		return escalatedMove(state, move)
	}
	if move.By != state.Turn() {
		return state, ErrNotYourTurn
	}
	return turnMove(state, move)
}

var systemMoves = map[Action]func(State, Move) (State, error){
	ActionSilence:           silence,
	ActionEscalationExpired: onlyFrom(StatusEscalated, StatusUnresolved),
	ActionSupersede:         onlyFrom(StatusOpen, StatusSuperseded),
	ActionJointCount:        onlyFrom(StatusEscalated, StatusJointCount),
}

func onlyFrom(from, to string) func(State, Move) (State, error) {
	return func(state State, move Move) (State, error) {
		if move.By != RoleSystem || state.Status != from {
			return state, ErrTransition
		}
		state.Status = to
		return state, nil
	}
}

func silence(state State, move Move) (State, error) {
	if move.By != RoleSystem || state.Status == StatusEscalated {
		return state, ErrTransition
	}
	if state.IsLastBounded {
		state.Status = StatusDeemed
		return state, nil
	}
	state.Status = StatusEscalated
	return state, nil
}

func withdraw(state State, move Move) (State, error) {
	if move.By != RoleClaimant {
		return state, ErrNotYourTurn
	}
	state.Status = StatusWithdrawn
	return state, nil
}

func turnMove(state State, move Move) (State, error) {
	if move.Action == ActionPropose {
		return propose(state, move), nil
	}
	if move.Action == ActionAccept {
		state.Status = StatusAccepted
		return state, nil
	}
	if move.Action == ActionMaintain && move.By == RoleRespondent {
		state.Status = StatusEscalated
		return state, nil
	}
	return state, ErrTransition
}

func propose(state State, move Move) State {
	used := &state.ClaimantProposals
	next := StatusOpen
	if move.By == RoleRespondent {
		used, next = &state.RespondentProposals, StatusCountered
	}
	if *used >= MaxProposalsPerSide {
		next = StatusEscalated
	} else {
		*used++
	}
	state.Status, state.LastProposalBy, state.IsLastBounded = next, move.By, move.IsBounded
	return state
}

func escalatedMove(state State, move Move) (State, error) {
	if move.By != RoleClaimant && move.By != RoleRespondent {
		return state, ErrTransition
	}
	if move.Action == ActionPropose {
		state.LastProposalBy, state.IsLastBounded = move.By, move.IsBounded
		return state, nil
	}
	if move.Action != ActionAccept {
		return state, ErrTransition
	}
	if state.LastProposalBy == move.By {
		return state, ErrNotYourTurn
	}
	state.Status = StatusAccepted
	return state, nil
}
