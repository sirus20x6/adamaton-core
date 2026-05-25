package workerregistry

import (
	"bufio"
	"context"
	"encoding/csv"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// retainedCPUFeatures is the allowlist of CPU feature flags we surface
// in evo.workers.cpu_features. Anything outside this set is dropped so
// the column stays useful for dispatch routing without ballooning with
// kernel-specific bits.
var retainedCPUFeatures = map[string]struct{}{
	"avx":      {},
	"avx2":     {},
	"avx512f":  {},
	"avx512vl": {},
	"sse4_1":   {},
	"sse4_2":   {},
	"aes":      {},
	"neon":     {},
	"asimd":    {},
	"sve":      {},
	"sve2":     {},
	"crypto":   {},
	"fp":       {},
}

// nodeNameEnv is the single knob that pins a worker's node identity (the
// `@<host>` suffix of its evo.workers id). It exists because one physical
// box can run several compose stacks: keying the suffix off the container
// kernel hostname (os.Hostname) let two stacks on the same machine register
// under different names and the Nodes UI rendered one box as two racks. By
// reading one explicit env var — set to a single value per physical host —
// every worker on that box registers under the same suffix, so a phantom
// second rack is impossible at the source. Honoured by the Python
// cluster-sidecar too (registry.py), so Go and Python agree.
const nodeNameEnv = "WORKER_HOSTNAME"

// resolveHostname returns the worker's node identity: WORKER_HOSTNAME when
// set, otherwise the container/kernel hostname, otherwise "unknown". The
// env takes precedence so identity no longer depends on the fragile
// compose `hostname:` key (or a random container-id hash when that key is
// absent). A one-time warning on the fallback path makes a misconfigured
// host visible instead of silently splitting into a second rack.
func resolveHostname(logger *logrus.Logger) string {
	if h := strings.TrimSpace(os.Getenv(nodeNameEnv)); h != "" {
		return h
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "unknown"
	}
	if logger != nil {
		logger.WithField("hostname", host).Warnf(
			"%s unset; using os.Hostname() for worker node identity "+
				"(set %s to one value per physical host so co-located stacks share a rack)",
			nodeNameEnv, nodeNameEnv)
	}
	return host
}

// Detect populates a Capabilities snapshot by probing the local host.
// Every probe is best-effort: a failure leaves the corresponding field
// at its zero value rather than returning an error. The single Info log
// at the end summarises what was found.
func Detect(logger *logrus.Logger) Capabilities {
	caps := Capabilities{
		CPUArch:     runtime.GOARCH,
		CPUCount:    runtime.NumCPU(),
		CPUFeatures: []string{},
	}

	caps.Hostname = resolveHostname(logger)

	caps.CPUFeatures = parseProcCPUInfo()
	caps.RAMGB = parseProcMemInfo()

	model, count, vramGB, driver := detectNvidiaGPU(logger)
	caps.GPUModel = model
	caps.GPUCount = count
	caps.GPUVRAMGB = vramGB
	caps.DriverVersion = driver

	caps.TailscaleIP = detectTailscaleIP()

	if logger != nil {
		logger.WithFields(logrus.Fields{
			"hostname":     caps.Hostname,
			"cpu_arch":     caps.CPUArch,
			"cpu_count":    caps.CPUCount,
			"cpu_features": caps.CPUFeatures,
			"ram_gb":       caps.RAMGB,
			"gpu_model":    caps.GPUModel,
			"gpu_count":    caps.GPUCount,
			"gpu_vram_gb":  caps.GPUVRAMGB,
			"driver":       caps.DriverVersion,
			"tailscale_ip": caps.TailscaleIP,
		}).Info("worker capability detection complete")
	}

	return caps
}

// parseProcCPUInfo reads /proc/cpuinfo and returns the deduplicated set
// of allowlisted CPU feature flags. Returns an empty (non-nil) slice on
// non-linux systems or read failure.
func parseProcCPUInfo() []string {
	out := []string{}
	if runtime.GOOS != "linux" {
		return out
	}
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return out
	}
	defer f.Close()

	// arm64 kernels expose flags under "Features"; everything else under
	// "flags". Pick the right prefix once based on GOARCH so we don't
	// double-count when both happen to appear.
	prefix := "flags"
	if runtime.GOARCH == "arm64" {
		prefix = "Features"
	}

	seen := map[string]struct{}{}
	scanner := bufio.NewScanner(f)
	// /proc/cpuinfo lines can be longer than the default 64 KiB buffer
	// on machines with very wide feature sets.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			continue
		}
		key := strings.TrimSpace(line[:colon])
		if key != prefix {
			continue
		}
		value := strings.TrimSpace(line[colon+1:])
		for _, tok := range strings.Fields(value) {
			if _, keep := retainedCPUFeatures[tok]; !keep {
				continue
			}
			if _, dup := seen[tok]; dup {
				continue
			}
			seen[tok] = struct{}{}
			out = append(out, tok)
		}
	}
	return out
}

// parseProcMemInfo reads /proc/meminfo MemTotal (kB) and returns the
// rounded GiB value. Returns 0 on non-linux systems or read failure.
func parseProcMemInfo() int {
	if runtime.GOOS != "linux" {
		return 0
	}
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "MemTotal:") {
			continue
		}
		fields := strings.Fields(line)
		// Expected shape: ["MemTotal:", "16384000", "kB"]
		if len(fields) < 2 {
			return 0
		}
		kb, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return 0
		}
		bytes := float64(kb) * 1024.0
		gib := bytes / (1024.0 * 1024.0 * 1024.0)
		return int(math.Round(gib))
	}
	return 0
}

// detectNvidiaGPU shells out to nvidia-smi to enumerate GPUs. On any
// failure (binary missing, no GPU, parse error, timeout) it returns
// zero values — callers must treat them as "no GPU".
func detectNvidiaGPU(logger *logrus.Logger) (model string, count int, vramGB int, driver string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "nvidia-smi",
		"--query-gpu=name,driver_version,memory.total",
		"--format=csv,noheader,nounits")
	out, err := cmd.Output()
	if err != nil {
		if logger != nil {
			logger.WithError(err).Debug("nvidia-smi not available")
		}
		return "", 0, 0, ""
	}

	reader := csv.NewReader(strings.NewReader(string(out)))
	reader.TrimLeadingSpace = true
	// nvidia-smi varies its field separator subtly across versions; the
	// csv reader's default comma works for current builds.
	records, err := reader.ReadAll()
	if err != nil {
		if logger != nil {
			logger.WithError(err).Debug("nvidia-smi output parse failed")
		}
		return "", 0, 0, ""
	}

	// On heterogeneous hosts (e.g. 3090 + 4090) we record the LOWEST VRAM
	// across cards rather than the max. Dispatch matches on what's
	// guaranteed-available: a job that demands 24 GiB must run on a card
	// that actually has 24 GiB, not a smaller sibling that happens to
	// share the host. Reporting the max would over-promise capacity.
	//
	// gpu_model still records the first card's name — heterogeneous
	// fleets are rare and the model field is informational, not used for
	// dispatch decisions.
	minVRAMMB := 0
	for i, row := range records {
		if len(row) < 3 {
			continue
		}
		name := strings.TrimSpace(row[0])
		drv := strings.TrimSpace(row[1])
		memStr := strings.TrimSpace(row[2])
		if i == 0 {
			model = name
			driver = drv
		}
		count++
		if mb, err := strconv.Atoi(memStr); err == nil && mb > 0 {
			if minVRAMMB == 0 || mb < minVRAMMB {
				minVRAMMB = mb
			}
		}
	}
	if minVRAMMB > 0 {
		vramGB = int(math.Round(float64(minVRAMMB) / 1024.0))
	}
	return model, count, vramGB, driver
}

// detectTailscaleIP returns the trimmed `tailscale ip -4` output, or
// empty string if the binary is missing / not on a tailnet.
func detectTailscaleIP() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "tailscale", "ip", "-4").Output()
	if err != nil {
		return ""
	}
	// `tailscale ip -4` may emit multiple addresses (one per line) when
	// the host has IPv4 plus an exit-node alias; pick the first.
	line := strings.TrimSpace(string(out))
	if nl := strings.IndexByte(line, '\n'); nl >= 0 {
		line = strings.TrimSpace(line[:nl])
	}
	return line
}
