package main

import "testing"

func TestCPUCounters(t *testing.T) {
	a, err := parseCPU("cpu 10 2 3 40 5 1 2 3 4 5\ncpu0 1 1 1 1")
	if err != nil || a != (cpuTimes{21, 45}) {
		t.Fatalf("%+v %v", a, err)
	}
	b, err := parseCPU("cpu 20 4 6 100 20 2 4 10 7 8")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := cpuPercent(a, b); err != nil || n != 25 {
		t.Fatalf("CPU %v %v", n, err)
	}
	for _, bad := range []string{"", "cpu0 1 2 3 4", "cpu 1 2", "cpu 1 bad 3 4"} {
		if _, err := parseCPU(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, next := range []cpuTimes{a, {20, 60}, {30, 44}} {
		if _, err := cpuPercent(a, next); err == nil {
			t.Errorf("accepted delta to %v", next)
		}
	}
}

func TestMemoryCounters(t *testing.T) {
	for _, tc := range []struct {
		data string
		want float64
	}{
		{"MemTotal: 1000 kB\nMemFree: 30 kB\nMemAvailable: 250 kB\n", 75},
		{"MemAvailable: 0 kB\nMemTotal: 10 kB", 100},
		{"MemTotal: 10 kB", -1}, {"MemTotal: 0 kB\nMemAvailable: 0 kB", -1},
		{"MemTotal: 3 kB\nMemAvailable: 4 kB", -1}, {"MemTotal: bad kB", -1},
	} {
		n, err := memoryPercent(tc.data)
		if tc.want < 0 && err == nil || tc.want >= 0 && (err != nil || n != tc.want) {
			t.Errorf("%q: got %v %v", tc.data, n, err)
		}
	}
}

func TestDiskCounters(t *testing.T) {
	for _, tc := range []struct {
		blocks, free, available uint64
		want                    int
	}{
		{100, 30, 20, 78}, {100, 100, 90, 0}, {100, 5, 0, 100}, {0, 0, 0, -1}, {5, 6, 0, -1}, {10, 2, 3, -1},
	} {
		n, err := diskPercent(tc.blocks, tc.free, tc.available)
		if tc.want < 0 && err == nil || tc.want >= 0 && (n != tc.want || err != nil) {
			t.Errorf("%+v: got %v %v", tc, n, err)
		}
	}
}
