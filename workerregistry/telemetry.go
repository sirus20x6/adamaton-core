package workerregistry

import (
	"bufio"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// procStatSnapshot is one observation of /proc/stat's aggregate `cpu`
// line. The heartbeat loop keeps the previous snapshot so each new
// sample can compute a delta — a single /proc/stat read in isolation
// gives totals since boot, which is useless for a live percentage.
type procStatSnapshot struct {
	// total is the sum of every jiffy field on the cpu line.
	total uint64
	// busy is everything except `idle` (column 4) and `iowait`
	// (column 5). Matching what `top` and `htop` show as "cpu used".
	busy uint64
	// valid is false when the read failed or we're on a non-Linux
	// host; callers should ignore the snapshot in that case.
	valid bool
}

// sampleCPUPct reads /proc/stat once and returns the busy-percentage
// computed against prev. The fresh snapshot is also returned so the
// caller can pass it back in on the next tick.
//
// On the first call (prev.valid == false) the delta is meaningless, so
// pct is returned as NaN — the caller should treat NaN as "no value
// yet" and write SQL NULL.
//
// Best-effort: a read failure or non-Linux host yields NaN + an
// invalid snapshot. No error is returned; telemetry is not load-bearing.
func sampleCPUPct(prev procStatSnapshot) (pct float64, snap procStatSnapshot) {
	pct = math.NaN()
	snap = readProcStat()
	if !snap.valid || !prev.valid {
		return pct, snap
	}
	if snap.total <= prev.total {
		// Counter wrap or zero delta — nothing useful to report this
		// tick. Keep the snapshot so the next tick has a baseline.
		return pct, snap
	}
	totalDelta := float64(snap.total - prev.total)
	busyDelta := float64(snap.busy - prev.busy)
	if totalDelta <= 0 {
		return pct, snap
	}
	pct = (busyDelta / totalDelta) * 100.0
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct, snap
}

// readProcStat parses the aggregate `cpu` line at the top of /proc/stat.
// Fields after the label: user nice system idle iowait irq softirq
// steal guest guest_nice. We sum all of them as `total` and exclude
// idle + iowait for `busy`.
func readProcStat() procStatSnapshot {
	if runtime.GOOS != "linux" {
		return procStatSnapshot{}
	}
	f, err := os.Open("/proc/stat")
	if err != nil {
		return procStatSnapshot{}
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		return procStatSnapshot{}
	}
	line := scanner.Text()
	if !strings.HasPrefix(line, "cpu ") && !strings.HasPrefix(line, "cpu\t") {
		return procStatSnapshot{}
	}
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return procStatSnapshot{}
	}
	var total, busy uint64
	for i, tok := range fields[1:] {
		v, err := strconv.ParseUint(tok, 10, 64)
		if err != nil {
			return procStatSnapshot{}
		}
		total += v
		// i == 3 is idle, i == 4 is iowait — exclude from busy.
		if i != 3 && i != 4 {
			busy += v
		}
	}
	return procStatSnapshot{total: total, busy: busy, valid: true}
}

// sampleMemUsedGB reads /proc/meminfo and returns (MemTotal -
// MemAvailable) in GiB as a float. Mirrors the calculation `free`,
// `htop`, and most monitoring tools use for "memory in use" — strictly
// better than MemTotal - MemFree, which ignores reclaimable cache and
// always over-reports.
//
// Returns NaN on non-Linux / parse failure so the caller can map to
// SQL NULL.
func sampleMemUsedGB() float64 {
	if runtime.GOOS != "linux" {
		return math.NaN()
	}
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return math.NaN()
	}
	defer f.Close()

	var totalKB, availableKB int64
	var haveTotal, haveAvailable bool
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			if v, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
				totalKB = v
				haveTotal = true
			}
		case "MemAvailable:":
			if v, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
				availableKB = v
				haveAvailable = true
			}
		}
		if haveTotal && haveAvailable {
			break
		}
	}
	if !haveTotal || !haveAvailable {
		return math.NaN()
	}
	usedKB := totalKB - availableKB
	if usedKB < 0 {
		usedKB = 0
	}
	return float64(usedKB) / (1024.0 * 1024.0)
}

// sampleLoadAvg1m reads /proc/loadavg and returns the first field (the
// 1-minute load average). NaN on non-Linux / parse failure.
func sampleLoadAvg1m() float64 {
	if runtime.GOOS != "linux" {
		return math.NaN()
	}
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return math.NaN()
	}
	fields := strings.Fields(string(b))
	if len(fields) < 1 {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

// floatPtrOrNil converts a sample to a *float64 the pgx Exec call can
// pass through as either a REAL value or SQL NULL. NaN, Inf, and
// negative values all map to nil — they would only confuse the gauge UI.
func floatPtrOrNil(v float64) interface{} {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return nil
	}
	return v
}
