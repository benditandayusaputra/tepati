package domain

import "github.com/benditandayusaputra/tepati/api/internal/kernel"

const secondsPerHour = 3600

type DisputeCount struct {
	Status                           string
	Count, Resolved, ResolvedSeconds int64
}

type DisputeSummary struct {
	Opened, Resolved, Running int64
	AverageHours              *int64
	Outcomes                  []DisputeCount
}

func SummarizeDisputes(counts []DisputeCount) DisputeSummary {
	summary := DisputeSummary{Outcomes: []DisputeCount{}}
	var resolvedSeconds int64
	for _, count := range counts {
		summary.Opened += count.Count
		summary.Resolved += count.Resolved
		resolvedSeconds += count.ResolvedSeconds
		if count.Count > 0 {
			summary.Outcomes = append(summary.Outcomes, count)
		}
	}
	summary.Running = summary.Opened - summary.Resolved
	if summary.Resolved > 0 {
		average := kernel.RoundHalfUp(resolvedSeconds, summary.Resolved*secondsPerHour)
		summary.AverageHours = &average
	}
	return summary
}
