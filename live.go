package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const historySize = 512

// liveState keeps the counters that rates and usage are computed from.
type liveState struct {
	rx, tx uint64
	at     time.Time
	hist   history
	tick   int
}

func (s *liveState) update(in *Info, byMemory bool) {
	now := time.Now()
	cur := readCPUTimes()
	list := readProcesses()
	processUsage(in.Processes, list, in.cpuSample, cur)
	sortProcesses(list, byMemory)
	in.Processes = list
	in.CPU.NoUsage = len(cur) == 0 || len(in.cpuSample) != len(cur)
	if !in.CPU.NoUsage {
		in.CPU.Total = usage(in.cpuSample[0], cur[0])
		in.CPU.PerCore = in.CPU.PerCore[:0]
		for i := 1; i < len(cur); i++ {
			in.CPU.PerCore = append(in.CPU.PerCore, usage(in.cpuSample[i], cur[i]))
		}
	}
	in.cpuSample = cur
	in.CPU.CurGHz = curFreq()
	in.CPU.Temp = cpuTemp()
	in.CPU.Load, in.CPU.Procs = loadAvg()
	in.Mem = memory()
	if f := strings.Fields(readTrim("/proc/uptime")); len(f) > 0 {
		if d, err := time.ParseDuration(f[0] + "s"); err == nil {
			in.Uptime = d
		}
	}

	s.tick++
	if s.tick%5 == 0 {
		in.Disks = disks()
		in.Bat = battery()
		in.Desk = desktopSettings()
	}
	if s.tick%30 == 0 {
		in.Packages = packages()
		in.WM, in.Session, in.Displays = windowManager()
	}
	if s.tick%10 == 0 {
		iface := in.Net.Iface
		in.Net = network()
		if in.Net.Iface != iface {
			s.rx, s.tx = in.Net.RX, in.Net.TX
			s.hist.rx, s.hist.tx = nil, nil
			s.at = time.Time{}
		}
	}

	rx, tx := netBytes(in.Net.Iface)
	if dt := now.Sub(s.at).Seconds(); !s.at.IsZero() && dt > 0 {
		s.hist.rx = push(s.hist.rx, rateOf(s.rx, rx, dt))
		s.hist.tx = push(s.hist.tx, rateOf(s.tx, tx, dt))
	}
	s.rx, s.tx, s.at = rx, tx, now
	in.Net.RX, in.Net.TX = rx, tx
	s.hist.cpu = push(s.hist.cpu, in.CPU.Total)
}

func rateOf(prev, cur uint64, dt float64) float64 {
	if cur < prev {
		return 0
	}
	return float64(cur-prev) / dt
}

func push(v []float64, x float64) []float64 {
	v = append(v, x)
	if len(v) > historySize {
		v = v[len(v)-historySize:]
	}
	return v
}

// themeStamp changes when the theme needs a reload: the color file changed,
// or, for the active theme, the theme or the wallpaper changed.
func themeStamp(spec string, t *Theme) string {
	var b strings.Builder
	for _, path := range []string{t.File, t.Wallpaper} {
		if path != "" {
			if st, err := os.Stat(path); err == nil {
				fmt.Fprintf(&b, "%s|%d|%d", path, st.Size(), st.ModTime().UnixNano())
			}
		}
	}
	if spec == "" {
		_, name, wall := currentThemeDir()
		b.WriteString("|" + name + "|" + wall)
	}
	return b.String()
}

// runLive draws the dashboard and redraws it on every interval, as btop
// does. It also reloads the theme when the theme changes on disk.
func runLive(o options, t *Theme) error {
	interval := time.Duration(max(250, o.interval)) * time.Millisecond
	in := collect(120 * time.Millisecond)
	st := &liveState{}
	st.rx, st.tx, st.at = in.Net.RX, in.Net.TX, time.Now()
	st.hist.cpu = []float64{in.CPU.Total}
	stamp := themeStamp(o.theme, t)

	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	restore := func() {}
	if ts, ok := rawMode(os.Stdin, 1, 0); ok {
		restore = ts.restore
	}
	out.WriteString("\x1b[?1049h\x1b[?25l")
	out.Flush()
	defer func() {
		out.WriteString("\x1b[0m\x1b[?25h\x1b[?1049l")
		out.Flush()
		restore()
	}()

	keys := make(chan byte, 8)
	go func() {
		buf := make([]byte, 16)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(keys)
				return
			}
			// A lone escape is the Esc key. Longer sequences are other keys.
			for i := 0; i < n; i++ {
				if buf[i] == 0x1b && i+1 < n {
					if i+2 < n && buf[i+1] == '[' {
						switch buf[i+2] {
						case 'A':
							keys <- 'k'
						case 'B':
							keys <- 'j'
						}
						i += 2
						continue
					}
					break
				}
				keys <- buf[i]
			}
		}
	}()
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGWINCH)
	defer signal.Stop(sig)

	var prev []string
	lastW, lastH := 0, 0
	lay := layout{hist: &st.hist, d: detail{cpuH: 4, netH: 2}}
	draw := func() {
		cols, rows := termSize()
		w := cols
		if o.width > 0 {
			w = min(o.width, cols)
		}
		lay.clock = time.Now().Format("15:04:05")
		lay.interval = interval.Milliseconds()
		lay.clampOffset(t, in, w, rows)
		lines := dashboard(t, in, w, rows, lay)

		// Send only the lines that changed since the last frame. A new size
		// or a new theme repaints the whole screen.
		if cols != lastW || rows != lastH {
			prev, lastW, lastH = nil, cols, rows
		}
		if prev == nil {
			out.WriteString(rst() + "\x1b[2J")
		}
		for i, l := range lines {
			if i < len(prev) && prev[i] == l {
				continue
			}
			// A line that fills the row leaves the cursor on the last cell,
			// where an erase would delete the right border.
			el := "\x1b[K"
			if vlen(l) >= cols {
				el = ""
			}
			fmt.Fprintf(out, "\x1b[%d;1H%s%s", i+1, compactSGR(rst()+l+rst()), el)
		}
		if len(prev) > len(lines) {
			fmt.Fprintf(out, "\x1b[%d;1H%s\x1b[J", len(lines)+1, rst())
		}
		prev = lines
		out.Flush()
	}

	reload := func() {
		next := themeStamp(o.theme, t)
		if next == stamp {
			return
		}
		nt, err := loadTheme(o.theme, false)
		if err != nil {
			return
		}
		t = nt
		stamp = themeStamp(o.theme, t)
		setCanvas(o, t)
		in.Desk = desktopSettings()
		in.Terminal, in.TermFont = terminal()
		prev = nil
	}

	draw()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if lay.paused {
				continue
			}
			st.update(in, lay.byMemory)
			reload()
			draw()
		case k, ok := <-keys:
			switch {
			case !ok || k == 'q' || k == 'Q' || k == 0x1b || k == 3:
				return nil
			case k == 'p' || k == 't':
				if lay.focus == k {
					lay.focus = 0
				} else {
					lay.focus = k
				}
				lay.offset = 0
			case k == 's':
				lay.byMemory = !lay.byMemory
				sortProcesses(in.Processes, lay.byMemory)
				lay.offset = 0
			case k == ' ':
				lay.paused = !lay.paused
				if !lay.paused {
					st.update(in, lay.byMemory)
					reload()
				}
			case lay.focus != 0 && k == 'j':
				lay.offset++
			case lay.focus != 0 && k == 'k':
				lay.offset--
			case k == '+' || k == '=':
				interval = min(interval+250*time.Millisecond, 10*time.Second)
				ticker.Reset(interval)
			case k == '-' || k == '_':
				interval = max(interval-250*time.Millisecond, 250*time.Millisecond)
				ticker.Reset(interval)
			default:
				continue
			}
			draw()
		case s := <-sig:
			if s != syscall.SIGWINCH {
				return nil
			}
			prev = nil
			draw()
		}
	}
}
