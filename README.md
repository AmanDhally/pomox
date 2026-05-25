# pomox — Terminal Pomodoro Timer

A simple, customizable Pomodoro timer for your terminal, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## Features

- Work and break timer sessions
- Pomodoro cycles with long break support
- Task chaining with user confirmation prompts
- Real-time progress bar visualization
- Keyboard shortcuts to adjust time mid-session
- Pause and resume sessions
- Skip to next session
- Cross-platform desktop notifications
- Chime sound on session completion (with `--quiet` to suppress)
- Clean, minimal terminal UI with ASCII art timer fonts
- Custom commands when timers complete

### Statistics

Track your productivity with `pomox stats`:

- **Duration ratio** — total work vs break time
- **Streak tracker** — current and best consecutive work-day streaks
- **Stacked bar chart** — daily pomodoros broken down by task title, switchable between 7-day / 30-day / 1-year views
- **Bar chart** — daily work hours for the past 7 days
- **4-month heatmap** — GitHub-style activity visualization

> Heatmap icons require a [Nerd Font](https://www.nerdfonts.com/)

## Usage

Work sessions:

```bash
pomox                    # work session (25 min default)
pomox 30m                # 30-minute work session
pomox 45m 15m            # 45-minute work with 15-minute break
pomox -t "write report"  # work session with custom title (or --title)
pomox --quiet            # suppress completion chime
```

Break sessions:

```bash
pomox break              # break session
pomox break 10m          # 10-minute break session
```

View statistics:

```bash
pomox stats              # view productivity stats
```

In the stats view, press `1` / `2` / `3` to switch the stacked chart between **7 days**, **30 days**, and **1 year**.

## Installation

### Go

```bash
go install github.com/AmanDhally/pomox@latest
```

### Build from Source

```bash
git clone https://github.com/AmanDhally/pomox
cd pomox
go build -o pomox .
```

### Pre-built Binaries

Download pre-built binaries from the [releases page](https://github.com/AmanDhally/pomox/releases/latest).

## Configuration

pomox looks for its config file in the following order:

1. **Current directory**: `pomox.yaml` (or legacy `pomo.yaml`)
2. **System config directory**:
   - **Linux / macOS**: `~/.config/pomox/pomox.yaml`
   - **Windows**: `%APPDATA%\pomox\pomox.yaml`
3. **Built-in defaults** if no config file is found

> **Upgrading from pomo?** pomox automatically migrates your session history from `~/.local/state/pomo/pomo.db` and falls back to `~/.config/pomo/pomo.yaml` on first run. No manual migration needed.

Example `pomox.yaml`:

```yaml
# action to take after session completion
# options: "ask" | "start" | "quit"
onSessionEnd: "ask"

asciiArt:
  enabled: true
  # available fonts: "mono12" | "rebel" | "ansi" | "ansiShadow"
  font: mono12
  color: "#5A56E0"

sound:
  enabled: true
  file: ""  # empty = system default (Glass.aiff on macOS, freedesktop on Linux)

work:
  duration: 25m
  title: work session
  notification:
    enabled: true
    urgent: false
    title: work finished
    message: time to take a break

break:
  duration: 5m

longBreak:
  enabled: true
  after: 4
  duration: 15m
```

See [pomox.yaml](pomox.yaml) for a full example.

### Sound

pomox plays a brief system chime when each session ends. To disable:

```bash
pomox --quiet        # suppress sound for this run
```

Or disable permanently in `pomox.yaml`:

```yaml
sound:
  enabled: false
```

To use a custom sound file:

```yaml
sound:
  enabled: true
  file: ~/sounds/chime.mp3
```

### Key Bindings

#### Timer Controls

| Key            | Action                    |
| -------------- | ------------------------- |
| `↑` / `k`      | Increase time by 1 minute |
| `Space`        | Pause/Resume timer        |
| `←` / `h`      | Reset to initial duration |
| `s`            | Skip to next session      |
| `q` / `Ctrl+C` | Quit                      |

#### Stats View

| Key | Action           |
| --- | ---------------- |
| `1` | Show last 7 days |
| `2` | Show last 30 days |
| `3` | Show last 1 year |
| `q` / `Ctrl+C` | Quit |

#### Confirmation Dialog

| Key            | Action                          |
| -------------- | ------------------------------- |
| `y`            | Confirm (Yes)                   |
| `n`            | Cancel (No)                     |
| `s`            | Start short session (2 minutes) |
| `Tab`          | Toggle selection                |
| `Enter`        | Submit choice                   |
| `q` / `Ctrl+C` | Quit                            |

## Credits

pomox is a fork of [pomo](https://github.com/Bahaaio/pomo) by [Bahaaio](https://github.com/Bahaaio), which provided the original timer, Bubble Tea TUI, notification system, and statistics foundation.

Additions in this fork:
- Stacked bar chart in stats view with time-range selector (7d / 30d / 1 year)
- Count labels printed inside each bar
- Built-in session completion chime (`--quiet` flag to suppress)
- Session history and config auto-migration from the original `pomo` paths

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) by Charm.

## License

MIT — see [LICENSE](LICENSE).
