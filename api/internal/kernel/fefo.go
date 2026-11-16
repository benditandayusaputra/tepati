package kernel

import (
	"errors"
	"slices"
	"time"
)

var ErrInsufficientStock = errors.New("insufficient stock")

type Batch[K comparable] struct {
	Key        K
	ExpiresOn  *time.Time
	ReceivedAt time.Time
	Remaining  int
}

type Allocation[K comparable] struct {
	Key K
	Qty int
}

func AllocateFEFO[K comparable](batches []Batch[K], qty int) ([]Allocation[K], error) {
	allocations := []Allocation[K]{}
	if qty <= 0 {
		return allocations, nil
	}
	ordered := slices.Clone(batches)
	slices.SortStableFunc(ordered, compareFEFO[K])
	left := qty
	for _, batch := range ordered {
		if left == 0 {
			break
		}
		taken := min(left, batch.Remaining)
		if taken <= 0 {
			continue
		}
		allocations = append(allocations, Allocation[K]{Key: batch.Key, Qty: taken})
		left -= taken
	}
	if left > 0 {
		return []Allocation[K]{}, ErrInsufficientStock
	}
	return allocations, nil
}

func compareFEFO[K comparable](a, b Batch[K]) int {
	switch {
	case a.ExpiresOn == nil && b.ExpiresOn != nil:
		return 1
	case a.ExpiresOn != nil && b.ExpiresOn == nil:
		return -1
	case a.ExpiresOn != nil && !a.ExpiresOn.Equal(*b.ExpiresOn):
		return a.ExpiresOn.Compare(*b.ExpiresOn)
	}
	return a.ReceivedAt.Compare(b.ReceivedAt)
}
