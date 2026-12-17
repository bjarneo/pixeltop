package main

import (
	"os"
	"strings"
	"testing"
)

func TestProcessStat(t *testing.T) {
	stat := "45 (job ) x\n\x1b) S 1 2 3 4 5 6 7 8 9 10 32 7 0 0 0 0 2 0 1234 65536 12 0"
	p, ok := parseProcess(45, stat)
	if !ok || p.name != "job ) x  " || p.state != "S" || p.ticks != 39 || p.start != 1234 || p.rss != 12*uint64(os.Getpagesize()) || p.cpu >= 0 {
		t.Fatalf("unexpected process: %+v", p)
	}
	for _, s := range []string{"", "45 (exit) Z", strings.Replace(stat, "65536 12", "65536 -1", 1)} {
		if _, ok := parseProcess(45, s); ok {
			t.Fatalf("accepted invalid stat: %q", s)
		}
	}
}

func TestProcessUsageAndSort(t *testing.T) {
	prev := []process{{pid: 1, ticks: 11}, {pid: 2, ticks: 10}, {pid: 3, ticks: 0, start: 1}}
	cur := []process{{pid: 3, ticks: 100, start: 2, cpu: -1}, {pid: 2, ticks: 15, rss: 1024}, {pid: 1, ticks: 26, rss: 100}}
	processUsage(prev, cur, []cpuTimes{{total: 30}, {}, {}}, []cpuTimes{{total: 50}, {}, {}})
	if cur[0].cpu >= 0 || cur[1].cpu != 50 || cur[2].cpu != 150 {
		t.Fatalf("usage: %+v", cur)
	}
	sortProcesses(cur, false)
	if cur[0].pid != 1 || cur[2].pid != 3 {
		t.Fatalf("CPU order: %+v", cur)
	}
	sortProcesses(cur, true)
	if cur[0].pid != 2 {
		t.Fatalf("RSS order: %+v", cur)
	}
}

func TestCompactDashboardAndProcessScroll(t *testing.T) {
	th := builtinTheme()
	in := fakeInfo()
	in.Processes = []process{{name: "browser", cpu: 120}, {name: "editor", cpu: 9}, {name: "server", cpu: 4}}
	lay := layout{hist: &history{}}
	out := strings.Join(dashboard(th, in, 24, 6, lay), "\n")
	for _, s := range []string{"cpu", "mem", "net", "browser", "120.0%"} {
		if !strings.Contains(out, s) {
			t.Fatalf("missing %s in smallest tile: %q", s, out)
		}
	}
	lay.focus, lay.offset = 'p', 10
	lay.clampOffset(th, in, 40, 6)
	out = strings.Join(dashboard(th, in, 40, 6, lay), "\n")
	if lay.offset != 1 || strings.Contains(out, "browser") || !strings.Contains(out, "server") {
		t.Fatalf("last page: %q", out)
	}
	lay.clampOffset(th, in, 40, 20)
	if lay.offset != 0 {
		t.Fatal("offset did not reset when the terminal grew")
	}
}
