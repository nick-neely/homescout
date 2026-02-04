package analysis

import (
	"math"
	"sort"
	"time"

	"homescout/pkg/output"
)

func RollingAverage(results []output.SpeedtestResult, since time.Time) float64 {
	var sum float64
	var count int
	for _, result := range results {
		if result.Timestamp.After(since) {
			sum += result.DownloadMbps
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func Percentile(results []output.SpeedtestResult, since time.Time, percentile float64) float64 {
	var values []float64
	for _, result := range results {
		if result.Timestamp.After(since) {
			values = append(values, result.DownloadMbps)
		}
	}
	if len(values) == 0 {
		return 0
	}
	if percentile <= 0 {
		return values[0]
	}
	if percentile >= 100 {
		return values[len(values)-1]
	}
	sort.Float64s(values)
	rank := (percentile / 100) * float64(len(values)-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))
	if lower == upper {
		return values[lower]
	}
	weight := rank - float64(lower)
	return values[lower]*(1-weight) + values[upper]*weight
}

func Degraded(results []output.SpeedtestResult, threshold float64) bool {
	if len(results) < 2 {
		return false
	}
	var sum float64
	var count int
	for i := len(results) - 2; i >= 0 && count < 3; i-- {
		sum += results[i].DownloadMbps
		count++
	}
	if count == 0 {
		return false
	}
	average := sum / float64(count)
	latest := results[len(results)-1].DownloadMbps
	return latest < average*(1-threshold)
}
