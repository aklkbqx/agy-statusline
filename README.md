> [!IMPORTANT]
> **Merged into [`agy-swap`](https://github.com/aklkbqx/agy-swap) (v3.1.0+)** — This standalone repository is now archived.
>
> The statusline HUD, interactive TUI Studio, and Click-to-Switch engine now live directly inside **`agy-swap`** (`agy-swap statusline` / `agy-swap statusline ui`, with an automatic `agy-statusline` compatibility symlink).
>
> - **Install / upgrade**: `brew install aklkbqx/agy-swap/agy-swap` (see the [agy-swap install guide](https://agy-swap.aklkbqx.com/install.html))
> - **Statusline docs & guide**: [docs/statusline.md](https://github.com/aklkbqx/agy-swap/blob/main/docs/statusline.md) · [Statusline automation guide](https://agy-swap.aklkbqx.com/guides/statusline-automation/)
> - Existing `~/.config/agy-statusline/config.json` preferences continue to work automatically with `agy-swap statusline`.

<div align="center">

# agy-statusline

**Customizable statusline HUD and interactive TUI Studio for Google Antigravity CLI (`agy`)**

[![Release](https://img.shields.io/github/v/release/aklkbqx/agy-statusline?color=7aa2f7&label=Release&style=flat-square)](https://github.com/aklkbqx/agy-statusline/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-73daca.svg?style=flat-square)](LICENSE)
[![Go stdlib](https://img.shields.io/badge/Dependencies-0%20(Go%20stdlib)-bb9af7?style=flat-square)](go.mod)
[![Platforms](https://img.shields.io/badge/Platform-macOS%20%7C%20Linux%20%7C%20Windows-7dcfff?style=flat-square)](https://github.com/aklkbqx/agy-statusline/releases)

<br/>

<img src="docs/assets/studio-demo.gif" alt="agy-statusline interactive TUI Studio switching themes, previewing 8 layouts, cycling Studio views, editing rows in Compose, and adjusting styles live" width="900" />

<p>
  <a href="docs/assets/studio-demo.mp4">Watch HD video (MP4)</a> ·
  <a href="#install">Install</a> ·
  <a href="#tui-studio">TUI Studio</a> ·
  <a href="#layouts">Layouts</a> ·
  <a href="#themes">Themes</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#security-and-privacy">Security</a>
</p>

</div>

`agy-statusline` is a single static Go binary with zero external dependencies that turns `agy`'s status line into a responsive HUD. It displays live Gemini and Claude/GPT quota gauges, context usage, Git status, and a multi-account [`agy-swap`](https://agy-swap.aklkbqx.com/) Fleet Deck — and includes a built-in TUI Studio to customize layouts, rows, widgets, and themes without editing config files by hand.

## Install

Pre-built binaries for macOS, Linux, and Windows (`arm64` and `amd64`) are published on [GitHub Releases](https://github.com/aklkbqx/agy-statusline/releases) with SHA-256 verification.

### 1. Download the binary

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/aklkbqx/agy-statusline/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/aklkbqx/agy-statusline/main/install.ps1 | iex
```

**Go (1.27+)**

```sh
go install github.com/aklkbqx/agy-statusline/cmd/agy-statusline@latest
```

### 2. Enable in Antigravity CLI

```sh
agy-statusline install
```

This adds a fail-open `statusLine` entry to `~/.gemini/antigravity-cli/settings.json` while keeping all other settings untouched. By default it stacks underneath `agy`'s built-in row.

```sh
agy-statusline install --replace   # Replace agy's built-in row instead of stacking
agy-statusline uninstall           # Revert settings.json at any time
```

### 3. Customize (optional)

Run `agy-statusline` with no arguments inside any terminal to open **TUI Studio**, or run `agy-statusline doctor` to verify your setup.

```sh
agy-statusline
```

## Adaptive HUD and Fleet Deck

<p align="center">
  <img src="docs/assets/hud-showcase.png" alt="agy-statusline HUD in idle, thinking, and confirm states at 142 columns, plus responsive collapse at 96 and 52 columns" width="900" />
</p>

- **Live quota and context telemetry**: Tracks 5-hour and 7-day Gemini (`GEM`) or Claude/GPT (`3P`) pools with half-step gauges, burn-rate pace warnings (`▲`), reset countdowns (`↻2h04m`), prompt cache hit ratio (`⌁84%`), and recent token jumps (`+14k`).
- **Active turn and alert states**: Switches badge tint and icon between idle (`⬢`), active turn (`◆ THINKING` / `TOOL` / `STREAM`), and tool confirmation (`◉ CONFIRM`), with subagent (`◈`), background task (`◷`), and artifact (`✦`) counters.
- **Multi-account `agy-swap` Fleet Deck**: When `~/.gemini/agy-swap/accounts.json` exists, Row 2 lists reserve accounts ordered by readiness (`ready` → `partial` → `cooldown`) and flags the top swap target (`⇄ SWAP READY`) when your active pool runs low. Switching to a Claude or GPT model automatically switches the view to `3P` quotas. See the [agy-swap statusline guide](https://agy-swap.aklkbqx.com/guides/statusline-automation/).
- **Responsive from wide monitors to split panes**: Measures exact Unicode display widths (including Thai combining marks) and steps down cleanly across 7 breakpoints, collapsing to a single line on narrow panes without wrapping.
- **Low overhead**: Zero external Go packages, compiled binary cache for `agy-swap` state, and non-blocking background Git status refreshes (`GIT_OPTIONAL_LOCKS=0`) so renders stay sub-millisecond.

## TUI Studio

Running `agy-statusline` (or `agy-statusline ui`, `studio`, `config`) opens a full-screen interactive editor backed by `~/.config/agy-statusline/config.json`.

| Tab | What you can edit |
| :--- | :--- |
| **1 Themes** | Live-preview all 21 built-in palettes plus `auto` matching (`/` to filter) |
| **2 Layouts** | Hover-preview all 8 layout archetypes (`Enter` to apply, `e` to fork into Composer) |
| **3 Compose** | Place, reorder, or move widgets across **Row 1–3** and **Left / Center / Right** zones |
| **4 Style** | Segment chrome (`plain`, `pills`, `powerline`, `brackets`), alignment, density, dividers, meter format, gauge glyphs (`laser`, `block`, `dots`, `braille`, `slim`, `ascii`), separators, blink, and privacy mode |
| **5 Widgets** | Toggle 19 individual telemetry blocks on or off, or apply Full / Compact / Minimal presets |
| **6 Setup** | Install (`stack` / `replace`), uninstall, tune Git refresh cadence (`adaptive`, `fast`, `battery`, `sync`), set low-quota swap threshold, and view Doctor checks |

**Studio hotkeys**: `1`–`6` or `Tab` switch tabs · `v` cycles workspace views (**Atelier** split inspector, **Workbench** left sidebar, **Cards** tile gallery) · `p` toggles Live vs. Demo preview · `a` cycles `idle` / `thinking` / `confirm` · `w` tests `auto` / `142` / `96` / `52` column widths · `s` saves · `?` shows all keys. Mouse click and scroll are supported (`--no-mouse` disables mouse tracking).

## Layouts

<p align="center">
  <img src="docs/assets/layouts-gallery.png" alt="All 8 built-in agy-statusline layouts: cockpit, powerline, pills, stacked, centered, dashboard, ticker, and zen" width="900" />
</p>

Switch layouts from the CLI or inside Studio:

```sh
agy-statusline layouts             # Preview all 8 layouts in your terminal
agy-statusline layout powerline    # Switch persistent layout
agy-statusline layout reset        # Revert to cockpit
```

| Layout | Rows | Best for |
| :--- | :--- | :--- |
| `cockpit` | 2R | Default full-width split HUD with Fleet Deck on Row 2 |
| `powerline` | 2R | Connected shaded ribbon segments with angled arrows (``/``) |
| `pills` | 2R | Separate shaded capsule per telemetry group |
| `stacked` | 3R | Split panes — header on Row 1, dedicated wide gauges on Row 2, Fleet on Row 3 |
| `centered` | 2R | Three-column balance with Quota and Context meters anchored in the middle |
| `dashboard` | 3R | Hairline top frame separating header pills, telemetry deck, and Fleet strip |
| `ticker` | 2R | Left-packed continuous stream with no center gap on ultrawide monitors |
| `zen` | 1R | Single-line focus bar with compact pie gauges and inline swap counter |

Need a different arrangement? Press `3` in TUI Studio to open the **Row/Zone Composer** and arrange widgets across up to 3 rows (`←/→` change zone, `[/]` reorder, `m` move row, `Backspace` remove):

<p align="center">
  <img src="docs/assets/studio-compose.png" alt="agy-statusline TUI Studio Compose tab showing Row 1-3 Left/Center/Right widget slots and live Slot Board" width="900" />
</p>

## Themes

<p align="center">
  <img src="docs/assets/themes-gallery.png" alt="All 21 built-in agy-statusline palettes grouped into Dark, Light, and Accessibility & Native" width="840" />
</p>

Includes **21 built-in palettes** (13 dark, 4 light, and 4 accessibility/native modes including Okabe-Ito colorblind palettes and adaptive ANSI-16 `terminal`). By default, `agy-statusline` follows your `colorScheme` in `~/.gemini/antigravity-cli/settings.json` (falling back to `tokyo-night`).

```sh
agy-statusline themes                  # Preview all 21 palettes
agy-statusline themes --category light # Filter: dark | light | special (add --full for 2-row previews)
agy-statusline theme catppuccin-latte  # Pin a theme
agy-statusline theme auto              # Follow settings.json colorScheme again
```

## Glyph reference

| Glyph | Meaning | Notes |
| :--- | :--- | :--- |
| `⬢` / `◆` / `◉` | Idle / Active turn / Confirm required | Pill tint changes by state; `◆` and `◉` pulse via SGR `5` (`AGY_STATUSLINE_NO_BLINK=1` disables blink) |
| `━╸─` | Half-step quota and context bar | Low non-zero pools (`1%–9%`) keep a lit `╸` tip |
| `▲` | Burn-rate pace warning | Shown when usage is `>= 15%` ahead of elapsed window time |
| `↻2h04m` | Time until bucket resets | Shown when `5h < 100%` or `7d <= 30%` |
| `⌁84%` | Prompt cache hit ratio | Shown when cached reads are `>= 10%` of prompt tokens |
| `+14k` | Recent context token jump | Shown for 8 seconds after a turn adds `>= 500` tokens |
| `⇄` | Top ready swap account | Highlighted when active pool drops below threshold (default `25%`) |
| `●` / `◐` / `◌` | Fleet account state | Ready / Partial (other pool usable) / Cooldown or unavailable |
| `⌂` / `⧉` / `⎇` | Workspace / Linked Git worktree / Branch | Shows `+staged ~modified ?untracked ✖conflicts ↑ahead ↓behind` |
| `◈1` / `◷1` / `✦2` | Subagents / Background tasks / Artifacts | Hidden automatically when count is zero |

## Commands

| Command | Description |
| :--- | :--- |
| `agy-statusline` | Launch TUI Studio on a TTY, or render piped JSON from stdin |
| `agy-statusline ui [--no-mouse]` | Open TUI Studio explicitly (alias: `studio`) |
| `agy-statusline install [--replace]` | Register fail-open `statusLine` command in `settings.json` |
| `agy-statusline uninstall` | Revert `statusLine` in `settings.json` |
| `agy-statusline doctor` | Check binary, `settings.json`, Git, theme source, and `agy-swap` |
| `agy-statusline layout [name\|reset]` | Show or switch active layout archetype |
| `agy-statusline layouts [--compact]` | Preview all 8 built-in layouts |
| `agy-statusline theme [name\|auto]` | Show or switch active color theme |
| `agy-statusline themes [--category] [--full]` | Preview all 21 palettes |
| `agy-statusline config [show\|path\|reset]` | Open TUI Studio or inspect/reset `config.json` |
| `agy-statusline demo [--all] [--layout] [--theme] [--state]` | Render synthetic HUD previews (`idle` \| `thinking` \| `confirm`) |
| `agy-statusline version` | Print version and build commit |

For all environment variables (`AGY_STATUSLINE_THEME`, `AGY_STATUSLINE_SINGLE_LINE`, `AGY_CLI_HIDE_ACCOUNT_INFO`, `NO_COLOR`, etc.) and `config.json` options, see [docs/configuration.md](docs/configuration.md).

## Build from source

Requires Go 1.27 or newer:

```sh
git clone https://github.com/aklkbqx/agy-statusline.git
cd agy-statusline
make enable
```

## Troubleshooting

- **Older open `agy` panes show `exit status 127` / auto-disabled**: Long-lived `agy` sessions cache `statusLine.command` at startup. Run `agy-statusline install` (which writes a fail-open shell guard and a compatibility symlink at `~/.gemini/antigravity-cli/bin/agy-statusline`), then run `/statusline on` once in any pane that previously auto-disabled.
- **Upgrading while `agy` is open**: `install.sh` and `make install` replace binaries atomically (`mv -f`), preventing missing-binary races during statusline polls.

## Security and privacy

- **Offline and silent**: Makes zero network requests and collects no telemetry.
- **No credential access**: Reads only non-secret metadata from `~/.gemini/agy-swap/{config.json,accounts.json}`. Never reads `vault.json`, `oauth_creds.json`, or the OS Keychain.
- **Safe config edits**: `install` and `uninstall` validate existing JSON before writing, preserve unrelated keys, and write atomically with `0600` permissions.
- **Private local caches**: Ephemeral Git, session, and fleet caches are stored in your user cache directory (`0700` dir, `0600` files).
