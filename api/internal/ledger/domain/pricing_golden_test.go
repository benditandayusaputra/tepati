package domain

import (
	"encoding/json"
	"os"
	"testing"
)

type pricingGolden struct {
	Suggested []struct {
		Name          string `json:"name"`
		UnitCost      int64  `json:"unit_cost"`
		CommissionBPS int    `json:"commission_bps"`
		MarginBPS     int    `json:"margin_bps"`
		Price         int64  `json:"price"`
	} `json:"suggested"`
	Warnings []struct {
		Name          string `json:"name"`
		Model         string `json:"model"`
		Price         int64  `json:"price"`
		CommissionBPS int    `json:"commission_bps"`
		UnitCost      int64  `json:"unit_cost"`
		TargetBPS     int    `json:"target_bps"`
		Kind          string `json:"kind"`
		LossPerUnit   int64  `json:"loss_per_unit"`
		MarginBPS     int64  `json:"margin_bps"`
	} `json:"warnings"`
}

func TestAK_11_AND_BR_AKT_47_GoldenPricingVectors(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/golden/pricing.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden pricingGolden
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	for _, vector := range golden.Suggested {
		if got, err := SuggestedPrice(vector.UnitCost, vector.CommissionBPS, vector.MarginBPS); err != nil || got != vector.Price {
			t.Errorf("%s: got %d %v, want %d", vector.Name, got, err, vector.Price)
		}
	}
	for _, vector := range golden.Warnings {
		got := CheckPrice(PriceCheck{Model: vector.Model, Price: vector.Price, CommissionBPS: vector.CommissionBPS, UnitCost: vector.UnitCost, TargetBPS: vector.TargetBPS})
		want := PriceWarning{Kind: vector.Kind, LossPerUnit: vector.LossPerUnit, MarginBPS: vector.MarginBPS}
		if got != want {
			t.Errorf("%s: got %+v, want %+v", vector.Name, got, want)
		}
	}
}
