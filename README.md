# pixeltop

![The pixeltop dashboard with the palette and live process table](assets/screenshot.png)

`pixeltop` shows your palette and desktop settings beside live system data in the terminal. Find the processes that use the most CPU or memory. Press `Space` to pause the dashboard while you inspect a spike.

## Demo

![pixeltop reloads the colors live while the active Omarchy theme changes](assets/demo.gif)

The screenshot and [10-second demo](assets/demo.mp4) use sample data. The demo shows the built-in palette, `catppuccin-latte` and `gruvbox`.

## Views

| Command | What it shows |
| --- | --- |
| `pixeltop` | The live dashboard: theme, system, CPU, memory, processes, network and battery |
| `pixeltop --once` | One snapshot of the dashboard, for example in your shell startup file |
| `pixeltop palette` | Every theme color with hex values, WCAG contrast on the background, and a code and terminal preview |
| `pixeltop themes [text]` | A gallery of the installed Omarchy themes. Each card uses the colors and wallpaper of its theme |

## Keys in the dashboard

| Key | Action |
| --- | --- |
| `p` | Open the process table. Press `p` again to return. |
| `t` | Open the palette, desktop settings and system details. Press `t` again to return. |
| `j`, `k`, `↓`, `↑` | Scroll through the process table or theme details. |
| `s` | Sort by CPU use or resident memory. The down arrow marks the active column. |
| `Space` | Pause or resume updates. You can still sort and scroll. |
| `+` | Make the refresh interval 250 ms longer |
| `-` | Make the refresh interval 250 ms shorter. The minimum is 250 ms |
| `q`, `Esc` or `Ctrl+C` | Quit |

The `CPU%` column counts one fully active logical CPU as 100%. A process can use more than 100%. A dash means that the process has no comparable sample yet. `RSS` shows resident memory in bytes with binary units. `S` shows the Linux process state. On narrow terminals the table keeps the name and both measurements.

## Fullscreen and small terminals

The dashboard adapts when you resize the terminal or switch to fullscreen. The shortcut row stays at the bottom.

- **Fullscreen:** At 100 columns and 37 rows, system details and graphs sit above the process table. When space permits, each logical CPU gets a meter. The process table uses more columns as the terminal grows. Read down each column, then move right.
- **Theme details:** Press `t` in a terminal with at least 100 columns to see color contrast and previews beside the desktop settings.

- **Width:** Below 100 columns, the dashboard usually shows one panel per row. At 140 columns it can show three panels across. Short windows can show four panels across at 200 columns.
- **Short terminals:** From 90 columns, a short terminal such as a phone in landscape gets two columns when one column would have to drop about two boxes.
- **Height:** Each column reduces graph height and detail to fit. A very short window shows the theme, CPU, RAM, network and top process. Use `p` or `t` to inspect the details.
- **Narrow boxes:** Boxes use short labels and short color names, so that the values keep their room.
- **Minimum:** The dashboard needs 24 columns and 6 rows. A smaller terminal shows a message.
- **Bandwidth:** The live view skips unchanged lines and repeated color codes.
- **ARM boards:** `pixeltop` names ARM cores from their part number, for example `Cortex-A72`, and reads the board name from the device tree.
- **Android:** Android hides CPU times from apps such as Termux. The cpu box then shows `usage not available` instead of a false 0%.

The `palette` view also collapses: below 59 columns, each color takes two rows. The `themes` gallery shows fewer cards in each row.

## Install

`pixeltop` runs on Linux. It is made for Omarchy, and it also works on other Linux systems.

To install the release binary, download `pixeltop-0.1.0-linux-amd64.tar.gz` from the [latest release](../../releases/latest). Then run:

```sh
tar -xzf pixeltop-0.1.0-linux-amd64.tar.gz
install -Dm755 pixeltop-0.1.0-linux-amd64/pixeltop ~/.local/bin/pixeltop
```

## Build from source

Building needs Go 1.26 or later.

```sh
make build      # builds ./pixeltop
make install    # copies it to ~/.local/bin
make test       # runs the tests
make release    # writes dist/pixeltop-VERSION-linux-amd64.tar.gz and SHA256SUMS
```

To use another Go command, set `GO`. For example: `make build GO="mise exec go@1.27.1 -- go"`.

## Usage

```sh
pixeltop                                  # live dashboard for the active theme
pixeltop -i 500                           # refresh every 500 ms
pixeltop --once                           # print one snapshot and exit
pixeltop --theme tokyo-night              # preview an installed theme
pixeltop --theme ./colors.toml            # watch a theme file while you edit it
pixeltop palette --theme kanagawa         # all colors of a theme
pixeltop themes kanagawa                  # gallery, filtered by name
```

| Flag | Effect |
| --- | --- |
| `-t`, `--theme NAME` | Use an installed theme, a theme folder, or a color file |
| `-i`, `--interval MS` | Set the refresh interval. The default is 1000 |
| `-1`, `--once` | Print one snapshot of the dashboard and exit |
| `-w`, `--width N` | Set the output width. The default is the terminal width |
| `--color MODE` | Set the color output: `auto`, `truecolor`, `256` or `none` |
| `--bg` | Paint the theme background behind the output |
| `--no-bg` | Never paint the theme background |

When the output is not a terminal, `pixeltop` prints one snapshot. For example, `pixeltop | less -R` shows a snapshot.

A preview of a theme that is not active paints the background of that theme. The colors then look as they do on a desktop that uses the theme. To turn this off, use `--no-bg`.

## Theme sources

`pixeltop` uses the first source that it finds:

1. The active Omarchy theme in `~/.local/state/omarchy/current/theme`.
2. The 16 colors, foreground and background that the terminal reports through OSC 4, 10 and 11.
3. The built-in `pixeltop` palette.

The `--theme` flag reads these files, in this order: `colors.toml`, `alacritty.toml`, `kitty.conf` and `ghostty.conf`. A theme name is looked up in `~/.config/omarchy/themes` and then in `$OMARCHY_PATH/themes`.

The dashboard reloads the theme on each refresh when one of these changes:

- The active Omarchy theme or its wallpaper.
- The color file of the theme. Use this to watch a `colors.toml` while you edit it.

Missing keys in `colors.toml` get the same fallback values as `omarchy-theme-color` gives them. For example, `orange` falls back to `yellow`, and each `bright_*` color is the base color mixed with 20% white. The palette view thus shows the colors that Omarchy writes into your app configs.

## Wallpapers

Only the `themes` gallery draws wallpapers. `pixeltop` reads PNG, JPEG, GIF and WebP files. It caches thumbnails in `~/.cache/pixeltop/thumbs`.

## Colors

`pixeltop` uses 24-bit color by default. It uses 256 colors when `TERM` is `linux` or the terminal is Apple Terminal. It prints plain text when `NO_COLOR` is set.

## Data sources

All system data comes from `/proc`, `/sys` and `/etc/os-release`. `pixeltop` runs four short commands when they exist: `hyprctl` for the Hyprland version and monitors, `gsettings` for GTK settings, `fc-match` for the monospace font, and your shell for its version. Each command has a 600 ms timeout. The live dashboard runs `gsettings` again every 5 refreshes, and `hyprctl` every 30 refreshes.
