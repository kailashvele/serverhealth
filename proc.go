package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type cpuTimes struct{ busy, idle uint64 }

func parseCPU(data string) (cpuTimes, error) {
	line, _, _ := strings.Cut(data, "\n")
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return cpuTimes{}, fmt.Errorf("missing aggregate CPU counters")
	}
	var t cpuTimes
	// guest and guest_nice are already included in user and nice.
	for i, field := range fields[1:min(len(fields), 9)] {
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return cpuTimes{}, err
		}
		if i == 3 || i == 4 {
			t.idle += n
		} else {
			t.busy += n
		}
	}
	return t, nil
}

func cpuPercent(a, b cpuTimes) (float64, error) {
	if b.busy < a.busy || b.idle < a.idle || a == b {
		return 0, fmt.Errorf("CPU counters reset or did not advance")
	}
	busy := float64(b.busy - a.busy)
	return 100 * busy / (busy + float64(b.idle-a.idle)), nil
}

func memoryPercent(data string) (float64, error) {
	var total, available uint64
	var found bool
	for line := range strings.SplitSeq(data, "\n") {
		key, value, _ := strings.Cut(line, ":")
		if key != "MemTotal" && key != "MemAvailable" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) != 2 || fields[1] != "kB" {
			return 0, fmt.Errorf("invalid %s", key)
		}
		n, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0, err
		}
		if key == "MemTotal" {
			total = n
		} else {
			available = n
			found = true
		}
		if total > 0 && found {
			break
		}
	}
	if total == 0 || !found || available > total {
		return 0, fmt.Errorf("missing or inconsistent memory counters")
	}
	return 100 * float64(total-available) / float64(total), nil
}

// Match df's upward rounding and exclude blocks reserved for privileged users.
func diskPercent(blocks, free, available uint64) (int, error) {
	if free > blocks || available > free || blocks-free+available == 0 {
		return 0, fmt.Errorf("invalid filesystem counters")
	}
	used := blocks - free
	return int(math.Ceil(100 * float64(used) / float64(used+available))), nil
}
