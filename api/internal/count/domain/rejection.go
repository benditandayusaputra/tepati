package domain

import "github.com/benditandayusaputra/tepati/api/internal/kernel"

const (
	RejectReturnedQty    = "RETURNED_QTY_WRONG"
	RejectReturnReason   = "RETURN_REASON_WRONG"
	RejectRemainingQty   = "REMAINING_QTY_WRONG"
	RejectOther          = "OTHER"
	proposalField        = "proposal"
	proposalInvalidCode  = "PROPOSAL_INVALID"
	proposalSameAsRecord = "PROPOSAL_UNCHANGED"
)

var ErrLockedByPayment = kernel.Rule("COUNT_LOCKED_BY_PAYMENT")

type RejectionLine struct {
	ProductKey string
	Recorded   int
	Remaining  int
	Returned   int
}

type proposalRule struct {
	isValid   func(line RejectionLine, proposed int) bool
	isChanged func(line RejectionLine, proposed int) bool
	isBounded func(line RejectionLine, proposed int) bool
}

var proposalRules = map[string]proposalRule{
	RejectReturnedQty: {
		isValid:   func(line RejectionLine, proposed int) bool { return proposed >= 0 && proposed <= line.Returned },
		isChanged: func(line RejectionLine, proposed int) bool { return proposed != line.Returned },
		isBounded: func(RejectionLine, int) bool { return true },
	},
	RejectReturnReason: {
		isValid:   func(line RejectionLine, proposed int) bool { return proposed >= 0 && proposed <= line.Returned },
		isChanged: func(_ RejectionLine, proposed int) bool { return proposed > 0 },
		isBounded: func(RejectionLine, int) bool { return true },
	},
	RejectRemainingQty: {
		isValid: func(line RejectionLine, proposed int) bool {
			return proposed >= line.Returned && proposed <= line.Recorded
		},
		isChanged: func(line RejectionLine, proposed int) bool { return proposed != line.Remaining },
		isBounded: func(line RejectionLine, proposed int) bool {
			return kernel.IsWithinTolerance(proposed-line.Remaining, line.Recorded)
		},
	},
}

func ClassifyRejection(reason string, lines []RejectionLine, proposal map[string]int64) (bool, error) {
	rule, isStructured := proposalRules[reason]
	if !isStructured {
		return false, nil
	}
	byKey := make(map[string]RejectionLine, len(lines))
	for _, line := range lines {
		byKey[line.ProductKey] = line
	}
	isBounded, hasChange := true, false
	for key, value := range proposal {
		line, found := byKey[key]
		proposed := int(value)
		if !found || int64(proposed) != value || !rule.isValid(line, proposed) {
			return false, kernel.Invalid(proposalField, proposalInvalidCode)
		}
		hasChange = hasChange || rule.isChanged(line, proposed)
		isBounded = isBounded && rule.isBounded(line, proposed)
	}
	if !hasChange {
		return false, kernel.Invalid(proposalField, proposalSameAsRecord)
	}
	return isBounded, nil
}
