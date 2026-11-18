package domain

import (
	"strings"
	"testing"
)

func TestBR_AKT_37_ChecklistBlocksAndWarns(t *testing.T) {
	passing := ClosingFacts{HasMonthEnded: true, IsDepreciationDone: true, IsTrialBalanced: true}
	checks := ChecklistOf(passing)
	codes := []string{CheckMonthEnded, CheckDepreciation, CheckNoNegativeStock, CheckTrialBalanced, CheckNoGoodsInTransit, CheckNoOpenDisputes}
	for index, code := range codes {
		if checks[index].Code != code || !checks[index].IsPassed || checks[index].Names == nil {
			t.Errorf("check %d = %+v", index, checks[index])
		}
	}
	if !CanClose(checks) {
		t.Fatal("all passed must close")
	}
	warned := ChecklistOf(ClosingFacts{HasMonthEnded: true, IsDepreciationDone: true, IsTrialBalanced: true, GoodsInTransit: 2, OpenDisputes: 1})
	if !CanClose(warned) || warned[4].IsPassed || warned[4].Count != 2 || warned[4].IsBlocking || warned[5].Count != 1 {
		t.Fatalf("warnings must not block: %+v", warned)
	}
	blocked := ChecklistOf(ClosingFacts{HasMonthEnded: true, IsDepreciationDone: true, IsTrialBalanced: true, NegativeProducts: []string{"Roti Manis"}})
	if CanClose(blocked) || blocked[2].Count != 1 || blocked[2].Names[0] != "Roti Manis" {
		t.Fatalf("negative stock must block: %+v", blocked[2])
	}
	if CanClose(ChecklistOf(ClosingFacts{IsDepreciationDone: true, IsTrialBalanced: true})) {
		t.Fatal("running month must block")
	}
}

func TestBR_AKT_38_ReopenReasonLength(t *testing.T) {
	if reason, err := ReopenReason("  Salah catat  "); err != nil || reason != "Salah catat" {
		t.Fatalf("reason = %q %v", reason, err)
	}
	for _, raw := range []string{"ab", strings.Repeat("x", 501)} {
		if _, err := ReopenReason(raw); !isInvalid(err, "REASON_LENGTH") {
			t.Errorf("%d runes err = %v", len(raw), err)
		}
	}
}
