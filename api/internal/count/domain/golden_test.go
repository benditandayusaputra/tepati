package domain

import (
	"encoding/json"
	"os"
	"testing"
)

type moneyCase struct {
	Name          string `json:"name"`
	Model         string `json:"model"`
	Qty           int    `json:"qty"`
	RetailPrice   int64  `json:"retail_price"`
	DepositPrice  int64  `json:"deposit_price"`
	CommissionBPS int    `json:"commission_bps"`
	Gross         int64  `json:"gross"`
	Store         int64  `json:"store"`
	Consignor     int64  `json:"consignor"`
}

type moneyGolden struct {
	Cases []moneyCase `json:"cases"`
	Total Money       `json:"total"`
}

func TestBR_STL_17_MoneyGoldenVectorsShared(t *testing.T) {
	content, err := os.ReadFile("../../../testdata/golden/consignment.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden moneyGolden
	if err := json.Unmarshal(content, &golden); err != nil {
		t.Fatal(err)
	}
	total := Money{}
	for index, vector := range golden.Cases {
		terms := Terms{PricingModel: vector.Model, RetailPrice: vector.RetailPrice, DepositPrice: vector.DepositPrice, CommissionBPS: vector.CommissionBPS}
		got := MoneyOf(terms, vector.Qty)
		want := Money{Gross: vector.Gross, Store: vector.Store, Consignor: vector.Consignor}
		if got != want {
			t.Fatalf("%s = %+v, want %+v", vector.Name, got, want)
		}
		if index < 4 {
			total = total.Add(got)
		}
	}
	if total.Gross != 858500 || total.Store != 167313 || total.Consignor != 691187 {
		t.Fatalf("table 14.5 total = %+v", total)
	}
}
