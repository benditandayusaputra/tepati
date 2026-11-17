package domain

import (
	"sort"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Stock struct {
	Qty   int64
	Value int64
}

func (s Stock) OutValue(n int64) int64 {
	if n <= 0 || s.Qty <= 0 {
		return 0
	}
	if n >= s.Qty {
		return s.Value
	}
	return kernel.RoundHalfUp(s.Value*n, s.Qty)
}

func (s Stock) Take(n int64) (Stock, int64) {
	value := s.OutValue(n)
	return Stock{Qty: s.Qty - n, Value: s.Value - value}, value
}

func (s Stock) Put(n, value int64) Stock {
	return Stock{Qty: s.Qty + n, Value: s.Value + value}
}

type Pool string

const (
	PoolTransit   Pool = "TRANSIT"
	PoolStore     Pool = "STORE"
	PoolSold      Pool = "SOLD"
	PoolDiscarded Pool = "DISCARDED"
	PoolRestocked Pool = "RESTOCKED"
)

var poolOrder = []Pool{PoolTransit, PoolStore, PoolSold, PoolDiscarded, PoolRestocked}

var poolAccounts = map[Pool]string{
	PoolTransit: GoodsInTransit, PoolStore: GoodsAtStores, PoolSold: COGS, PoolDiscarded: UnsoldExpense, PoolRestocked: FinishedGoods,
}

var discardReasons = map[string]bool{
	"EXPIRED": true, "DAMAGED_PRODUCT": true, "DISPOSED": true, "EXPIRED_STORE_FAULT": true,
}

func ReturnPoolOf(reason string, isPerishable bool) Pool {
	if discardReasons[reason] || isPerishable {
		return PoolDiscarded
	}
	return PoolRestocked
}

type Pools map[Pool]Stock

func (p Pools) Clone() Pools {
	cloned := Pools{}
	for pool, stock := range p {
		cloned[pool] = stock
	}
	return cloned
}

func (p Pools) Shift(deltas map[Pool]int64, journal *Builder, tag string) {
	sources, destinations := split(deltas)
	for _, destination := range destinations {
		for need := deltas[destination]; need > 0 && len(sources) > 0; {
			source := sources[0]
			moved := min(need, -deltas[source])
			p.move(source, destination, moved, journal, tag)
			deltas[source] += moved
			need -= moved
			if deltas[source] == 0 {
				sources = sources[1:]
			}
		}
	}
}

func (p Pools) move(from, to Pool, n int64, journal *Builder, tag string) {
	remaining, value := p[from].Take(n)
	p[from] = remaining
	p[to] = p[to].Put(n, value)
	journal.Move(poolAccounts[to], poolAccounts[from], value, tag)
}

func split(deltas map[Pool]int64) ([]Pool, []Pool) {
	sources, destinations := []Pool{}, []Pool{}
	for _, pool := range poolOrder {
		switch {
		case deltas[pool] < 0:
			sources = append(sources, pool)
		case deltas[pool] > 0:
			destinations = append(destinations, pool)
		}
	}
	sort.SliceStable(sources, func(i, j int) bool { return sources[i] == PoolStore && sources[j] != PoolStore })
	return sources, destinations
}

type ProductStock struct {
	Stock        Stock
	LastUnitCost int64
}

func (f ProductStock) Issue(n, fallbackUnitCost int64) (ProductStock, int64) {
	available := max(min(n, f.Stock.Qty), 0)
	remaining, value := f.Stock.Take(available)
	shortfall := n - available
	shortfallValue := shortfall * f.unitCostOr(fallbackUnitCost)
	remaining = Stock{Qty: remaining.Qty - shortfall, Value: remaining.Value - shortfallValue}
	return ProductStock{Stock: remaining, LastUnitCost: f.LastUnitCost}, value + shortfallValue
}

func (f ProductStock) Restock(n, value int64) ProductStock {
	return ProductStock{Stock: f.Stock.Put(n, value), LastUnitCost: f.LastUnitCost}
}

func PoolAccount(pool Pool) string {
	return poolAccounts[pool]
}

func (f ProductStock) unitCostOr(fallback int64) int64 {
	if f.LastUnitCost > 0 {
		return f.LastUnitCost
	}
	return fallback
}

func (f ProductStock) Produce(n, value int64) (ProductStock, int64) {
	produced := Stock{Qty: n, Value: value}
	unitCost := kernel.RoundHalfUp(value, n)
	if f.Stock.Qty >= 0 {
		return ProductStock{Stock: f.Stock.Put(n, value), LastUnitCost: unitCost}, 0
	}
	covered := min(-f.Stock.Qty, n)
	alreadyIssued := f.Stock.OutValueNegative(covered)
	adjustment := produced.OutValue(covered) - alreadyIssued
	stock := Stock{Qty: f.Stock.Qty + n, Value: f.Stock.Value + value - adjustment}
	return ProductStock{Stock: stock, LastUnitCost: unitCost}, adjustment
}

func (s Stock) OutValueNegative(n int64) int64 {
	if s.Qty >= 0 || n <= 0 {
		return 0
	}
	return Stock{Qty: -s.Qty, Value: -s.Value}.OutValue(n)
}
