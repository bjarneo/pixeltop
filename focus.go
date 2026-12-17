package main

import (
	"fmt"
	"strings"
)

// Keep the same controls available when a tile has room for only one panel.
func (l layout) status(t *Theme, w int) string {
	key := func(k, label string) string { return fg(t.text(t.Accent)) + bold(k) + fg(t.Foreground) + " " + label }
	controls := []string{key("p", "processes"), key("t", "theme"), key("s", "sort")}
	if l.focus != 0 {
		controls = []string{key(string(l.focus), "back"), key("j/k", "scroll")}
		if l.focus == 'p' {
			controls = append(controls, key("s", "sort"))
		}
	}
	action := "pause"
	if l.paused {
		action = "resume"
	}
	controls = append(controls, key("space", action), key("+-", fmt.Sprintf("%dms", l.interval)), key("q", "quit"))
	left := strings.Join(controls, "  ")
	if vlen(left) > w-2 {
		left = strings.Join(controls[:len(controls)-3], "  ") + "  " + key("q", "quit")
	}
	if vlen(left) > w-2 {
		left = key("p", "ps") + " " + key("t", "theme") + " " + key("q", "quit")
		if l.focus != 0 {
			left = key(string(l.focus), "back") + " " + key("j/k", "scroll")
		}
	}
	right := fg(t.dim()) + l.clock
	if l.paused {
		right = fg(t.text(t.Orange)) + bold("PAUSED")
		if vlen(left)+vlen(right)+3 > w {
			left = key("space", "resume")
		}
	}
	return " " + pad(spread(left, right, w-2), w-2) + " "
}

func (l *layout) clampOffset(t *Theme, in *Info, w, rows int) {
	if l.offset <= 0 || w < minWidth || rows < minHeight {
		l.offset = 0
		return
	}
	limit := len(in.Processes) - (rows-4)*processColumns(w)
	if l.focus == 't' {
		limit = len(themePage(t, in, w)) - (rows - 1)
	}
	l.offset = max(0, min(l.offset, limit))
}

func themeLines(t *Theme, in *Info, w int) []string {
	info := themeInfo(t, in, inner(w), 0)
	info = append(info, "", fg(t.text(t.Blue))+bold("system"))
	return append(info, sysBox(t, in, w, 0).lines...)
}

func themePage(t *Theme, in *Info, w int) []string {
	left := w
	if w >= twoColumns {
		left = max(38, min(w*2/5, w-85))
	}
	info := themeLines(t, in, left)
	b := &box{title: "theme", color: t.Accent, right: t.Mode, lines: info}
	if left == w {
		return b.render(t, w, b.height())
	}
	palette := paletteView(t, w-left)
	return hjoin([]int{left, w - left}, b.render(t, left, max(len(palette), b.height())), palette)
}

func themeView(t *Theme, in *Info, w, rows int, lay layout) []string {
	page := themePage(t, in, w)
	if rows > 0 && len(page) > rows {
		start := min(lay.offset, len(page)-rows)
		return page[start : start+rows]
	}
	return page
}

func miniPalette(t *Theme) string {
	var strip strings.Builder
	for _, s := range t.swatches() {
		strip.WriteString(fg(s.Normal) + bg(s.Bright) + "▀")
	}
	return strip.String() + rst()
}

// With only six rows, the theme, CPU, RAM, network and busiest process
// still fit above the controls. Add detail as the window grows.
func compactDashboard(t *Theme, in *Info, w, rows int, l layout) []string {
	var lines []string
	add := func(s string) { lines = append(lines, pad(clip(s, w), w)) }
	accent := fg(t.text(t.Accent))
	chip := ""
	if depth != depthNone {
		chip = miniPalette(t)
	}
	add(spread(accent+bold(trunc(t.Name, w-vlen(chip)-1)), chip, w))
	metric := func(label string, value float64, available bool) {
		if !available {
			add(kv(t, label, 5, "not available"))
			return
		}
		add(fg(t.dim()) + pad(label, 5) + meter(t, w-10, value, t.heat()) + fg(t.Foreground) + " " + pct(value))
	}
	metric("cpu", in.CPU.Total, !in.CPU.NoUsage)
	metric("mem", float64(in.Mem.Used)/float64(max(1, in.Mem.Total)), in.Mem.Total > 0)
	net := "offline"
	if in.Net.Iface != "" {
		down, up := human(in.Net.RX), human(in.Net.TX)
		if h := l.hist; h != nil && len(h.rx) > 0 && len(h.tx) > 0 {
			down, up = rate(h.rx[len(h.rx)-1]), rate(h.tx[len(h.tx)-1])
		}
		net = fg(t.text(t.Cyan)) + "↓" + fg(t.Foreground) + down + " " + fg(t.text(t.Orange)) + "↑" + fg(t.Foreground) + up
	}
	add(spread(kv(t, "net", 5, net), fg(t.dim())+in.Net.Iface, w))
	if rows >= 8 && len(in.Disks) > 0 {
		d := in.Disks[0]
		metric("disk", float64(d.Used)/float64(max(1, d.Total)), d.Total > 0)
	}
	if rows >= 9 && in.Bat != nil {
		metric("bat", float64(in.Bat.Capacity)/100, true)
	}
	if rows-len(lines) < 4 {
		if len(in.Processes) > 0 {
			p := in.Processes[0]
			value := human(p.rss)
			if !l.byMemory && p.cpu >= 0 {
				value = fmt.Sprintf("%.1f%%", p.cpu)
			}
			add(spread(accent+"top  "+fg(t.Foreground)+trunc(p.name, w-len(value)-6), fg(t.Foreground)+value, w))
		}
		return lines
	}
	b := processBox(t, in, w, l, rows-len(lines)-3)
	return append(lines, b.render(t, w, b.height())...)
}
