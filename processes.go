package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type process struct {
	pid               int
	name, state       string
	start, ticks, rss uint64
	cpu               float64 // 100 is one busy logical CPU. A negative value means no sample.
}

// Linux puts the command in parentheses. It can contain spaces and even ')'.
func parseProcess(pid int, stat string) (process, bool) {
	lo, hi := strings.IndexByte(stat, '('), strings.LastIndexByte(stat, ')')
	if lo < 0 || hi <= lo {
		return process{}, false
	}
	f := strings.Fields(stat[hi+1:]) // Starts at field 3, state.
	if len(f) < 22 {
		return process{}, false
	}
	user, e1 := strconv.ParseUint(f[11], 10, 64)
	system, e2 := strconv.ParseUint(f[12], 10, 64)
	start, e3 := strconv.ParseUint(f[19], 10, 64)
	pages, e4 := strconv.ParseUint(f[21], 10, 64)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return process{}, false
	}
	name := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, stat[lo+1:hi])
	return process{pid: pid, name: name, state: f[0], start: start, ticks: user + system, rss: pages * uint64(os.Getpagesize()), cpu: -1}, true
}

func readProcesses() []process {
	dir, err := os.Open("/proc")
	if err != nil {
		return nil
	}
	defer dir.Close()
	names, _ := dir.Readdirnames(-1)
	var out []process
	for _, name := range names {
		pid, err := strconv.Atoi(name)
		if err != nil {
			continue
		}
		if p, ok := parseProcess(pid, readTrim("/proc/"+name+"/stat")); ok {
			out = append(out, p)
		}
	}
	return out
}

// Derive ticks per core from the same interval as the CPU graph. Check the
// start time too, since Linux can assign an old PID to a new process.
func processUsage(prev, cur []process, before, after []cpuTimes) {
	if len(before) < 2 || len(before) != len(after) || before[0].total >= after[0].total {
		return
	}
	scale := 100 * float64(len(after)-1) / float64(after[0].total-before[0].total)
	old := make(map[int]process, len(prev))
	for _, p := range prev {
		old[p.pid] = p
	}
	for i, p := range cur {
		if last, ok := old[p.pid]; ok && last.start == p.start && last.ticks <= p.ticks {
			cur[i].cpu = float64(p.ticks-last.ticks) * scale
		}
	}
}

func sortProcesses(list []process, memory bool) {
	slices.SortFunc(list, func(a, b process) int {
		cpu, rss := cmp.Compare(b.cpu, a.cpu), cmp.Compare(b.rss, a.rss)
		if memory {
			cpu, rss = rss, cpu
		}
		return cmp.Or(cpu, rss, cmp.Compare(a.pid, b.pid))
	})
}

// Each column needs room for the PID, state, command and both measurements.
func processColumns(w int) int { return max(1, w/56) }

// Read down a column before moving right. Keep the sort order across columns.
func processGrid(t *Theme, in *Info, w, rows int, lay layout) []string {
	limit := max(1, rows-3)
	count := min(processColumns(w), max(1, (len(in.Processes)+limit-1)/limit))
	widths := make([]int, count)
	blocks := make([][]string, count)
	for i := range count {
		widths[i] = (i+1)*w/count - i*w/count
		b := processBox(t, in, widths[i], lay, limit)
		if count > 1 {
			b.right = fmt.Sprintf("%d-%d of %d", lay.offset+1, min(lay.offset+limit, len(in.Processes)), len(in.Processes))
		}
		blocks[i] = b.render(t, widths[i], max(rows, b.height()))
		lay.offset += limit
	}
	return hjoin(widths, blocks...)
}

func processBox(t *Theme, in *Info, w int, lay layout, limit int) *box {
	iw := inner(w)
	list := in.Processes
	b := &box{title: "processes", color: t.Cyan, right: itoa(len(list)) + " total"}
	if len(list) == 0 {
		b.lines = []string{fg(t.dim()) + "not available"}
		return b
	}
	start := min(lay.offset, len(list))
	end := min(start+limit, len(list))
	if lay.focus == 'p' {
		b.right = fmt.Sprintf("%d-%d of %d", start+1, end, len(list))
	}
	// At phone widths drop the PID before either measurement.
	row := func(pid, name, state, cpu, rss string) string {
		left := ""
		if iw >= 31 {
			left = fg(t.dim()) + padLeft(pid, 7) + "  "
		}
		if iw >= 46 {
			left += fg(t.dim()) + pad(state, 2) + " "
		}
		right := padLeft(cpu, 8) + padLeft(rss, 7)
		return left + fg(t.Foreground) + pad(trunc(name, iw-vlen(left)-15), iw-vlen(left)-15) + right
	}
	cpu, rss := "CPU%", "RSS"
	if lay.byMemory {
		rss += "↓"
	} else {
		cpu += "↓"
	}
	b.lines = append(b.lines, row("PID", fg(t.dim())+"name", "S", fg(t.dim())+cpu, rss))
	for _, p := range list[start:end] {
		usage := "-"
		if p.cpu >= 0 {
			usage = fmt.Sprintf("%.1f", p.cpu)
		}
		mem := human(p.rss)
		if lay.byMemory {
			mem = fg(t.text(t.Green)) + mem
		} else {
			usage = fg(t.text(t.Cyan)) + usage
		}
		b.lines = append(b.lines, row(itoa(p.pid), p.name, p.state, usage, fg(t.Foreground)+mem))
	}
	return b
}
