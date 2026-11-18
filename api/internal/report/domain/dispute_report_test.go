package domain

import "testing"

func TestFR_RPT_10_DisputeSummaryAverageHoursRoundsHalfUp(t *testing.T) {
	accepted := SummarizeDisputes([]DisputeCount{{Status: "RESOLVED_ACCEPTED", Count: 2, Resolved: 2, ResolvedSeconds: 9000}})
	if accepted.AverageHours == nil || *accepted.AverageHours != 1 {
		t.Fatalf("average = %v", accepted.AverageHours)
	}
	mixed := SummarizeDisputes([]DisputeCount{
		{Status: "OPEN", Count: 2},
		{Status: "RESOLVED_ACCEPTED", Count: 2, Resolved: 2, ResolvedSeconds: 9000},
		{Status: "RESOLVED_REJECTED"},
		{Status: "WITHDRAWN", Count: 1, Resolved: 1, ResolvedSeconds: 5400},
	})
	if mixed.Opened != 5 || mixed.Resolved != 3 || mixed.Running != 2 || mixed.AverageHours == nil || *mixed.AverageHours != 1 {
		t.Fatalf("summary = %+v", mixed)
	}
	if len(mixed.Outcomes) != 3 || mixed.Outcomes[2].Status != "WITHDRAWN" {
		t.Fatalf("outcomes = %+v", mixed.Outcomes)
	}
	open := SummarizeDisputes([]DisputeCount{{Status: "OPEN", Count: 1}})
	if open.AverageHours != nil || open.Running != 1 {
		t.Fatalf("open = %+v", open)
	}
}
