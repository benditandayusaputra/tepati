package domain

type Sale struct {
	Batch          string
	Qty            int64
	Gross          int64
	StoreShare     int64
	ConsignorShare int64
	IsStoreFault   bool
}

type UnitMove struct {
	Batch  string
	Deltas map[Pool]int64
}

type CountFacts struct {
	Tag   string
	Sales []Sale
	Moves []UnitMove
}

func ConsignorCountJournal(facts CountFacts, pools map[string]Pools) *Builder {
	journal := NewBuilder()
	for _, sale := range facts.Sales {
		journal.Debit(StoreReceivable, sale.ConsignorShare, facts.Tag).
			Debit(StoreCommission, sale.StoreShare, facts.Tag).
			Credit(ConsignmentSales, sale.Gross, facts.Tag)
	}
	for _, move := range facts.Moves {
		batch := pools[move.Batch]
		if batch == nil {
			batch = Pools{}
			pools[move.Batch] = batch
		}
		batch.Shift(cloneDeltas(move.Deltas), journal, facts.Tag)
	}
	return journal
}

func cloneDeltas(deltas map[Pool]int64) map[Pool]int64 {
	cloned := make(map[Pool]int64, len(deltas))
	for pool, delta := range deltas {
		cloned[pool] = delta
	}
	return cloned
}

func StoreCountJournal(facts CountFacts, receivingAccount string) *Builder {
	journal := NewBuilder()
	for _, sale := range facts.Sales {
		if sale.IsStoreFault {
			journal.Move(ShrinkageExpense, PayableToConsignor, sale.ConsignorShare, facts.Tag)
			continue
		}
		journal.Debit(receivingAccount, sale.Gross, facts.Tag).
			Credit(PayableToConsignor, sale.ConsignorShare, facts.Tag).
			Credit(CommissionRevenue, sale.StoreShare, facts.Tag)
	}
	return journal
}

func SaleMoves(sales []Sale, returns []UnitMove) []UnitMove {
	byBatch := map[string]map[Pool]int64{}
	order := []string{}
	add := func(batch string, pool Pool, qty int64) {
		if byBatch[batch] == nil {
			byBatch[batch] = map[Pool]int64{}
			order = append(order, batch)
		}
		byBatch[batch][pool] += qty
		byBatch[batch][PoolStore] -= qty
	}
	for _, sale := range sales {
		if !sale.IsStoreFault && sale.Qty != 0 {
			add(sale.Batch, PoolSold, sale.Qty)
		}
	}
	for _, returned := range returns {
		for pool, qty := range returned.Deltas {
			add(returned.Batch, pool, qty)
		}
	}
	moves := make([]UnitMove, 0, len(order))
	for _, batch := range order {
		moves = append(moves, UnitMove{Batch: batch, Deltas: byBatch[batch]})
	}
	return moves
}
