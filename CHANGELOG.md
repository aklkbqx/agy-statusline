# Changelog

## [0.2.0] - 2026-12-03

### Added
- **Interactive TUI Studio (`agy-statusline` / `ui` / `studio` / `config`)**: Zero-dependency full-screen customization studio with 6 tabs (`Themes`, `Layouts`, `Compose`, `Style`, `Widgets`, `Setup`), live HUD stage preview (`[p]` Live/Demo, `[a]` State, `[w]` Width), mouse & keyboard navigation, and **3 switchable workspace views** cycled with `v` (`Atelier` split-pane inspector, `Workbench` left-rail sidebar, `Cards` multi-column tile gallery).
- **Multi-Layout Engine & Row/Zone Composer**: 8 built-in layout archetypes (`cockpit`, `powerline`, `pills`, `stacked`, `centered`, `dashboard`, `ticker`, `zen`) plus `custom` row/zone composition across Rows 1–3 (`Left`, `Center`, `Right`), segment chrome (`plain`, `pills`, `powerline`, `powerline-ascii`, `brackets`), alignment modes, spacing density, row divider rules, and meter formats (`bar-pct`, `pct-only`, `bar-only`, `pie`).
- **21 Built-in Themes**: Expanded palette library across Dark (13), Light (4), and Accessibility/Native (4, including adaptive ANSI-16 `terminal` and Okabe-Ito colorblind palettes) with `agy-statusline themes` / `theme` CLI commands and automatic `settings.json` `colorScheme` matching.
- **Persistent User Configuration (`~/.config/agy-statusline/config.json`)**: Atomic config writes with automatic legacy `theme` file inheritance, 19 per-widget visibility toggles, gauge/separator/pill/bar-scale styles, Git refresh profiles (`adaptive`, `fast`, `battery`, `sync`), low-quota swap threshold tuning, and `agy-statusline layout`, `layouts`, and `config` subcommands.

### Improved
- **Non-blocking SWR Git Cache & Hot-Path Performance**: Stale-while-revalidate Git polling with background refresh worker and locked atomic state writes keeping piped-stdin HUD renders sub-millisecond with zero external dependencies.

## [0.1.1] - 2026-11-19

### Fixed
- **Fail-open statusline guard (`exit status 127` prevention)**: `agy-statusline install` now wraps the `statusLine.command` entry in a POSIX/Windows shell check that falls back to `PATH` and exits `0` cleanly when the binary is absent, preventing `agy`'s 30-failure auto-disable banner (`--raw-command` restores a bare path).
- **Compatibility symlink**: When installing into `~/.gemini/antigravity-cli/settings.json`, `agy-statusline` maintains an atomic compatibility symlink at `~/.gemini/antigravity-cli/bin/agy-statusline` (removed cleanly on `uninstall`) without disturbing sibling files such as `agentapi`, so long-lived open `agy` sessions recover without restarting.
- **Atomic binary replacement**: `Makefile install` and `install.sh` now stage into a temporary file inside the destination directory and rename atomically (`mv -f`) so concurrent 300ms statusline polls never race a deleted binary.

## v0.1.0 (2026-11-18)

### Features
- Initial public release of `agy-statusline` with zero external Go dependencies.
- Full-width Left ↔ Right justified 2-row Cockpit HUD across 7 responsive terminal breakpoints (`>=144` down to `<48` cols) with Thai/Unicode combining-mark width precision.
- Seamless half-step Box-Drawing laser gauges (`━╸─`), surface pills, and 6 built-in themes (`tokyo-night`, `catppuccin`, `gruvbox`, `nord`, `dracula`, `mono`) auto-matched to `settings.json` `colorScheme` or `AGY_STATUSLINE_THEME`.
- Multi-account `agy-swap` Fleet Deck (Row 2) with pool-aware sorting (`ready`, `partial`, `cooldown`, `unavailable`), live cross-account quota memory, and `AGY_STATUSLINE_SINGLE_LINE=1` / `AGY_CLI_HIDE_ACCOUNT_INFO=1` toggles.
- 3-layer hybrid motion: active-turn Braille spinner & RGB shimmer, zero-CPU SGR `5` hardware pulse on critical limits, and live `+Nk` context delta & elapsed duration tracking.
- Cached Git porcelain v2 probe (`GIT_OPTIONAL_LOCKS=0`, 4s TTL) with linked worktree detection (`⧉`).
- Built-in CLI subcommands: `install`, `uninstall`, `doctor`, `demo`, `themes`, `render`, and `version`.
