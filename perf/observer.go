package main

import (
	"sort"
	"time"
)

type battleScanSampleS5 struct {
	ElapsedUS      int64  `json:"elapsed_us"`
	ProjectionUS   int64  `json:"projection_us"`
	DetailsUS      int64  `json:"details_us"`
	GuardUS        int64  `json:"guard_us"`
	ReadCalls      uint64 `json:"read_calls"`
	RequestedBytes uint64 `json:"requested_bytes"`
	ReadFailures   uint64 `json:"read_failures"`
	Projected      uint32 `json:"projected_units"`
	Actors         uint32 `json:"returned_actors"`
	Rejected       bool   `json:"projection_rejected"`
}

type battlePerformanceReportS5 struct {
	Time           time.Time `json:"time"`
	PID            uint32    `json:"pid"`
	Revision       string    `json:"revision"`
	IntervalMS     int64     `json:"interval_ms"`
	Requests       uint64    `json:"observer_requests"`
	RequestErrors  uint64    `json:"request_errors"`
	RequestTotalUS int64     `json:"request_total_us"`
	RequestMaxUS   int64     `json:"request_max_us"`
	Scans          uint64    `json:"battle_scans"`
	ScanTotalUS    int64     `json:"scan_total_us"`
	ScanP95US      int64     `json:"scan_p95_us"`
	ScanMaxUS      int64     `json:"scan_max_us"`
	ReadCalls      uint64    `json:"read_calls"`
	RequestedBytes uint64    `json:"requested_bytes"`
	ReadFailures   uint64    `json:"read_failures"`
	ProjectionUS   int64     `json:"projection_total_us"`
	DetailsUS      int64     `json:"details_total_us"`
	GuardUS        int64     `json:"guard_total_us"`
	Projected      uint64    `json:"projected_units_total"`
	Actors         uint64    `json:"returned_actors_total"`
	Rejected       uint64    `json:"projection_rejections"`
}

// Owned by the existing UI20 background watcher. No timers, hooks or game
// reads are introduced; every request and every scan contribute a sample.
type battlePerformanceWindowS5 struct {
	start   time.Time
	pid     uint32
	report  battlePerformanceReportS5
	samples []int64
}

func (w *battlePerformanceWindowS5) observe(now time.Time, pid uint32, elapsed time.Duration, sample *battleScanSampleS5, failed bool) *battlePerformanceReportS5 {
	if w.pid != pid || w.start.IsZero() {
		*w = battlePerformanceWindowS5{start: now, pid: pid}
	}
	r := &w.report
	r.Requests++
	us := elapsed.Microseconds()
	r.RequestTotalUS += us
	if us > r.RequestMaxUS {
		r.RequestMaxUS = us
	}
	if failed {
		r.RequestErrors++
	}
	if sample != nil {
		r.Scans++
		r.ScanTotalUS += sample.ElapsedUS
		if sample.ElapsedUS > r.ScanMaxUS {
			r.ScanMaxUS = sample.ElapsedUS
		}
		w.samples = append(w.samples, sample.ElapsedUS)
		r.ReadCalls += sample.ReadCalls
		r.RequestedBytes += sample.RequestedBytes
		r.ReadFailures += sample.ReadFailures
		r.ProjectionUS += sample.ProjectionUS
		r.DetailsUS += sample.DetailsUS
		r.GuardUS += sample.GuardUS
		r.Projected += uint64(sample.Projected)
		r.Actors += uint64(sample.Actors)
		if sample.Rejected {
			r.Rejected++
		}
	}
	if now.Sub(w.start) < 5*time.Second {
		return nil
	}
	out := *r
	out.Time, out.PID, out.Revision, out.IntervalMS = now, pid, "3.0.73-S3073.15", now.Sub(w.start).Milliseconds()
	if len(w.samples) > 0 {
		sort.Slice(w.samples, func(i, j int) bool { return w.samples[i] < w.samples[j] })
		out.ScanP95US = w.samples[(len(w.samples)*95+99)/100-1]
	}
	*w = battlePerformanceWindowS5{start: now, pid: pid, samples: w.samples[:0]}
	return &out
}
