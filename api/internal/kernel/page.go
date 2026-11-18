package kernel

import "time"

const (
	ListPageSize   = 25
	ListFetchLimit = ListPageSize + 1
)

type Cursor struct {
	At time.Time
	ID [16]byte
}

type ListFilter struct {
	Text  string
	From  *time.Time
	To    *time.Time
	After *Cursor
}

type Page[T any] struct {
	Items []T
	Next  *Cursor
}

func PageOf[T any](rows []T, cursorOf func(T) Cursor) Page[T] {
	if rows == nil {
		rows = []T{}
	}
	if len(rows) <= ListPageSize {
		return Page[T]{Items: rows}
	}
	kept := rows[:ListPageSize]
	next := cursorOf(kept[ListPageSize-1])
	return Page[T]{Items: kept, Next: &next}
}
