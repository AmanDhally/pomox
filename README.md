# pomox — Terminal Pomodoro Timer

[![Build](https://github.com/AmanDhally/pomox/actions/workflows/build.yml/badge.svg)](https://github.com/AmanDhally/pomox/actions/workflows/build.yml)
[![Latest Release](https://img.shields.io/github/release/AmanDhally/pomox.svg)](https://github.com/AmanDhally/pomox/releases/latest)

A simple, customizable Pomodoro timer for your terminal, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

---

## What's in pomox

pomox is a fork of [pomo](https://github.com/Bahaaio/pomo) with an extended statistics view and built-in audio notifications.

### Everything from the original pomo

| Feature | Description |
|---------|-------------|
| Work & break timer | Configurable durations, ASCII art countdown |
| Long break cycles | Auto-trigger long break after N work sessions |
| Pause / resume / skip | Full timer controls via keyboard |
| Confirmation dialog | Ask / auto-start / auto-quit after session ends |
| Short sessions | Extend a session by 2 minutes on the fly |
| Desktop notifications | Cross-platform via `beeep` |
| Post-session commands | Run arbitrary shell commands via `then:` in config |
| Session history | SQLite database, recorded automatically |
| `stats` TUI | Full-screen statistics view |
| Duration ratio bar | All-time work vs break breakdown |
| Weekly duration chart | Daily work hours for the past 7 days |
| 4-month heatmap | GitHub-style activity grid |
| Streak tracker | Current and best consecutive work-day streak |
| `stats --tasks` | Task breakdown table by title (count + duration) |
| Config via YAML | `pomox.yaml` with Viper, full schema |
| Cross-platform | macOS, Linux, Windows |
| ASCII art fonts | `mono12`, `rebel`, `ansi`, `ansiShadow` |

### Added in pomox

| Feature | Description |
|---------|-------------|
| **Stacked bar chart** | Pomodoros per day broken down by task title, with a color legend |
| **Time range selector** | Switch the stacked chart between 7-day, 30-day, and 1-year views (`1` / `2` / `3`) |
| **Count labels in bars** | Total pomodoro count printed inside each bar in the count chart |
| **Session completion chime** | Plays a brief system sound when any session ends (`afplay` on macOS, `paplay` on Linux) |
| **`--quiet` flag** | Suppress the chime for a single run |
| **`sound:` config section** | Enable/disable chime and set a custom audio file |
| **Auto-migration** | First run copies `~/.local/state/pomo/pomo.db` → `pomox.db`; config falls back to legacy pomo paths |

### Not yet in pomox

| Feature | Notes |
|---------|-------|
| Homebrew / winget packages | Original pomo has `brew install bahaaio/pomo/pomo`; pomox does not yet have a tap |
| Demo GIF | Screenshot assets still reference the original pomo UI |
| Windows sound support | `--quiet` is a no-op on Windows; sound is skipped silently |

---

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

Download from the [releases page](https://github.com/AmanDhally/pomox/releases/latest).

> **Upgrading from pomo?** pomox automatically migrates your session history on first run — no manual steps needed.

---

## Usage

### Work sessions

```bash
pomox                    # 25-minute work session (default)
pomox 30m                # 30-minute work session
pomox 45m 15m            # 45-minute work with 15-minute break
pomox -t "write report"  # session with a custom title (or --title)
pomox --quiet            # suppress completion chime
```

### Break sessions

```bash
pomox break              # default break session
pomox break 10m          # 10-minute break
```

### Statistics

```bash
pomox stats              # full-screen TUI statistics view
pomox stats --tasks      # task breakdown table (count + duration by title)
```

In the `stats` TUI, press **`1`** / **`2`** / **`3`** to switch the stacked chart range:

| Key | View |
|-----|------|
| `1` | Last 7 days (daily bars) |
| `2` | Last 30 days (daily bars) |
| `3` | Last 1 year (monthly bars) |

---

## Key Bindings

### Timer

| Key | Action |
|-----|--------|
| `↑` / `k` | Increase time by 1 minute |
| `Space` | Pause / Resume |
| `←` / `h` | Reset to initial duration |
| `s` | Skip to next session |
| `q` / `Ctrl+C` | Quit |

### Confirmation Dialog

| Key | Action |
|-----|--------|
| `y` | Confirm (start next session) |
| `n` | Cancel (quit) |
| `s` | Start a 2-minute short session |
| `Tab` | Toggle selection |
| `Enter` | Submit |
| `q` / `Ctrl+C` | Quit |

### Stats TUI

| Key | Action |
|-----|--------|
| `1` | 7-day range |
| `2` | 30-day range |
| `3` | 1-year range |
| `q` / `Ctrl+C` | Quit |

---

## Configuration

pomox searches for its config file in this order:

1. `pomox.yaml` in the current directory (also accepts legacy `pomo.yaml`)
2. `~/.config/pomox/pomox.yaml` (Linux / macOS) or `%APPDATA%\pomox\pomox.yaml` (Windows)
3. Built-in defaults (no config file required)

### Full `pomox.yaml` reference

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/AmanDhally/pomox/main/config/schema.json

# What to do when a session ends.
# Options: "ask" | "start" | "quit"
onSessionEnd: ask

asciiArt:
  enabled: true
  # Available fonts: "mono12" | "rebel" | "ansi" | "ansiShadow"
  font: mono12
  # Hex color or "none"
  color: "#5A56E0"

# Session completion chime.
sound:
  enabled: true
  # empty = system default (Glass.aiff on macOS, complete.oga on Linux)
  file: ""

work:
  duration: 25m
  title: work session
  notification:
    enabled: true
    urgent: false          # urgent = persistent/alert style notification
    title: work finished 🎉
    message: time to take a break
    icon: ~/path/to/icon.png   # optional
  # Shell commands run after session ends (parallel, 5-second timeout)
  then:
    - ["afplay", "~/sounds/chime.mp3"]   # example

break:
  duration: 5m
  title: break session
  notification:
    enabled: true
    urgent: false
    title: break over 😴
    message: back to work!
  # then:
  #   - [...]

longBreak:
  enabled: true
  after: 4        # trigger long break after this many work sessions
  duration: 15m
```

See [pomox.yaml](pomox.yaml) in the repo root for a ready-to-use example.

### Sound

pomox plays a brief system chime when any session (work or break) ends.

**Suppress for one run:**

```bash
pomox --quiet
pomox break --quiet
```

**Disable permanently** in `pomox.yaml`:

```yaml
sound:
  enabled: false
```

**Use a custom audio file:**

```yaml
sound:
  enabled: true
  file: ~/sounds/chime.mp3
```

Supported players: `afplay` (macOS), `paplay` (Linux). Windows is not yet supported for built-in sound; use the `then:` command runner instead.

### Post-session commands (`then`)

Run arbitrary commands after a session ends. Commands are run in parallel with a 5-second timeout. Use this for custom sounds, scripts, or integrations:

```yaml
work:
  then:
    - ["osascript", "-e", "display notification \"Done!\" with title \"pomox\""]
    - ["curl", "-X", "POST", "https://your-webhook.example.com/done"]
```

---

## Timer Fonts

| Font | Preview |
|------|---------|
| `mono12` | ![](.github/assets/mono12.png) |
| `rebel` | ![](.github/assets/rebel.png) |
| `ansi` | ![](.github/assets/ansi.png) |
| `ansiShadow` | ![](.github/assets/ansiShadow.png) |

> Heatmap in the stats view requires a [Nerd Font](https://www.nerdfonts.com/).

---

## Project Structure

```
pomox/
├── .github/
│   ├── assets/          # Screenshots and demo assets
│   └── workflows/       # GitHub Actions (build.yml, release.yml)
├── actions/             # Post-action runner (notifications, sound, commands)
├── cmd/                 # CLI commands (Cobra)
│   ├── root.go          # Root command (pomo work session)
│   ├── break.go         # Break sub-command
│   ├── stats.go         # Stats sub-command
│   └── runner.go        # Shared task runner
├── config/              # Config loading (Viper), defaults, schema
├── db/                  # SQLite session storage (sqlx)
├── ui/                  # Bubble Tea TUI
│   ├── ascii/           # ASCII art font rendering
│   ├── colors/          # Color palette
│   ├── confirm/         # End-of-session confirmation dialog
│   ├── stats/           # Statistics TUI
│   │   └── components/  # Bar chart, stacked chart, heatmap, streak, ratio
│   └── summary/         # Session summary (printed on exit)
└── pomox.go             # main()
```

---

## Credits

pomox is a fork of **[pomo](https://github.com/Bahaaio/pomo)** by [Bahaaio](https://github.com/Bahaaio).
The original project provided the timer engine, Bubble Tea TUI, notification system, heatmap, and session storage.

This fork adds the stacked stats chart, time-range selector, built-in audio chime, and auto-migration from the original pomo data paths.

Built with:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework by Charm
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — terminal styling by Charm
- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [Viper](https://github.com/spf13/viper) — config management
- [sqlx](https://github.com/jmoiron/sqlx) + [SQLite](https://modernc.org/sqlite) — session persistence

---

## License

MIT — see [LICENSE](LICENSE).
