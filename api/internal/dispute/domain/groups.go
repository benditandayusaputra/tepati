package domain

import "slices"

const (
	GroupActive = "ACTIVE"
	GroupClosed = "CLOSED"
)

var statusGroups = map[string][]string{
	"":          {},
	GroupActive: {StatusOpen, StatusCountered, StatusEscalated},
	GroupClosed: {StatusAccepted, StatusDeemed, StatusSuperseded, StatusJointCount, StatusUnresolved, StatusWithdrawn},
}

func StatusesOf(group string) ([]string, bool) {
	statuses, found := statusGroups[group]
	return slices.Clone(statuses), found
}
