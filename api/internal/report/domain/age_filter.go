package domain

const (
	AgeOverdue = "OVERDUE"
	AgeDueSoon = "DUE_SOON"
)

var agePredicates = map[string]func(OpenSettlement) bool{
	AgeOverdue: OpenSettlement.isOverdueUndisputed,
	AgeDueSoon: OpenSettlement.isDueSoon,
}

func (s OpenSettlement) HasAge(age string) bool {
	predicate, found := agePredicates[age]
	return found && predicate(s)
}
