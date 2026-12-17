package main

import (
	"bufio"
	"context"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

func readCPU() (cpuTimes, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuTimes{}, err
	}
	defer f.Close()
	// Skip the per-core and interrupt counters on large servers.
	line, err := bufio.NewReader(f).ReadString('\n')
	if err != nil {
		return cpuTimes{}, err
	}
	return parseCPU(line)
}

func GetCPUUsage(ctx context.Context) (float64, error) {
	before, err := readCPU()
	if err != nil {
		return 0, err
	}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-time.After(time.Second):
	}
	after, err := readCPU()
	if err != nil {
		return 0, err
	}
	return cpuPercent(before, after)
}

func GetMemoryUsage() (float64, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	return memoryPercent(string(data))
}

func GetDiskUsage() (int, error) {
	var fs unix.Statfs_t
	if err := unix.Statfs("/", &fs); err != nil {
		return 0, err
	}
	return diskPercent(uint64(fs.Blocks), uint64(fs.Bfree), uint64(fs.Bavail))
}
