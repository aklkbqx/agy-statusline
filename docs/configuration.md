# Configuration

`agy-statusline` works with zero configuration out of the box and integrates with both Google Antigravity CLI (`agy`) and [`agy-swap`](https://github.com/aklkbqx/agy-swap).

## `settings.json`

`agy-statusline install` edits only the `"statusLine"` object in `~/.gemini/antigravity-cli/settings.json` (while preserving all other keys):

```json
{
  "statusLine": {
    "type": "command",
    "command": "/path/to/agy-statusline",
    "enabled": true,
    "stack_with_default": true
  }
}
```

- Set `"stack_with_default": true` (default) to render `agy`'s native mode/model/retry row above the HUD.
- Set `"stack_with_default": false` (or run `agy-statusline install --replace`) to replace `agy`'s built-in row entirely.
- By default `agy-statusline install` wraps `command` in a fail-open shell guard (falling back to `PATH` and exiting `0` if the binary is absent) and maintains a compatibility symlink at `~/.gemini/antigravity-cli/bin/agy-statusline`. Pass `--raw-command` to write a bare binary path instead.

## Interactive TUI Studio & `config.json`

Running `agy-statusline` in an interactive terminal (or `agy-statusline ui` / `agy-statusline studio` / `agy-statusline config`) opens a full-screen, zero-dependency **TUI Studio** with a dynamic live HUD stage, **3 switchable workspace views** (`v` cycles `Atelier` split inspector, `Workbench` left sidebar, and `Cards` tile gallery), and **6 tabs**:

1. **Themes**: Browse and live-preview all 21 palettes + `auto` (`/` search filter).
2. **Layouts**: Browse and hover-preview **8 built-in layout archetypes** (`cockpit`, `powerline`, `pills`, `stacked`, `centered`, `dashboard`, `ticker`, `zen`) or press `e` to customize any layout in the Composer.
3. **Compose**: Build your own **Custom Row/Zone Layout** — place and reorder widgets across **Row 1 / Row 2 / Row 3** and **Left / Center / Right** zones (`←/→` zone, `[/]` reorder, `m` move row, `Backspace` remove, `Enter` add).
4. **Style**: Customize segment chrome (`plain`, `pills`, `powerline`, `powerline-ascii`, `brackets`), alignment (`split`, `left`, `three-zone`, `center`), spacing density (`compact`, `balanced`, `airy`), row divider rules (`none`, `thin`, `dashed`, `header`), meter format (`bar-pct`, `pct-only`, `bar-only`, `pie`), gauge glyphs (`laser`, `block`, `dots`, `braille`, `slim`, `ascii`), separators, pill framing, bar scale, single-line mode, blink effects, and privacy mode.
5. **Widgets**: Toggle individual telemetry blocks on or off.
6. **Setup**: Install (`--stack` or `--replace`), uninstall, tune Git refresh cadence (`adaptive`, `fast`, `battery`, `sync`) and low-quota swap highlight threshold (`10%–50%`), and inspect live Doctor diagnostics.

Preferences persist atomically to `~/.config/agy-statusline/config.json` (or `$AGY_STATUSLINE_CONFIG_DIR/config.json`). CLI helpers:

- `agy-statusline layouts [--compact] [--width N]`: preview all 8 built-in layouts.
- `agy-statusline layout [name|reset]`: show or switch active layout archetype.
- `agy-statusline config show | path | reset`: inspect or reset `config.json`.

## Themes (`21` Built-in Palettes)

Theme selection follows this precedence order:

1. Explicit flag (`agy-statusline demo --theme <name>`)
2. `AGY_STATUSLINE_THEME` environment variable
3. Persistent preference in `~/.config/agy-statusline/config.json` (set via TUI Studio or `agy-statusline theme <name>`; falls back to legacy `~/.config/agy-statusline/theme`)
4. `~/.gemini/antigravity-cli/settings.json` `"colorScheme"` auto-match (supports all 8 `agy` schemes including `terminal`, `light`, `dark`, `tokyo night`, `solarized dark`, `solarized light`, `colorblind-friendly dark`, `colorblind-friendly light`)
5. Fallback: `tokyo-night`

Available themes:

- **Dark (13)**: `tokyo-night`, `catppuccin` *(Mocha)*, `catppuccin-frappe`, `gruvbox`, `nord`, `dracula`, `rose-pine`, `kanagawa`, `everforest`, `one-dark`, `solarized-dark`, `github-dark`, `cyberpunk`
- **Light (4)**: `catppuccin-latte`, `solarized-light`, `github-light`, `rose-pine-dawn`
- **Accessibility & Native (4)**: `colorblind-dark`, `colorblind-light`, `terminal` *(adaptive ANSI-16)*, `mono`

Use `agy-statusline themes` (or `--category dark|light|special`, `--full`) to preview palettes, `agy-statusline theme <name>` to save a choice, and `agy-statusline theme auto` to clear it.

## Environment variables

| Variable | Values | Default | Effect |
| :--- | :--- | :--- | :--- |
| `AGY_STATUSLINE_THEME` | Any of the 21 built-in themes or aliases | Auto (`config` → `settings.json` → `tokyo-night`) | Selects the active color palette (TrueColor or `terminal` ANSI-16) |
| `AGY_STATUSLINE_CONFIG_DIR` | Directory path | `$XDG_CONFIG_HOME/agy-statusline` or `~/.config/agy-statusline` | Overrides where persistent `config.json` (and legacy `theme`) customization is stored |
| `AGY_STATUSLINE_SINGLE_LINE` | `1`, `true` | `0` | Forces single-row mode at all terminal widths (with inline `⇄N` swap badge on low quota) |
| `AGY_STATUSLINE_NO_BLINK` | `1`, `true` | `0` | Disables terminal SGR `5` hardware blink on critical alerts (`<= 15%` quota, `CONFIRM`, top swap target) |
| `AGY_STATUSLINE_GIT_TTL_MS` | Integer (`>= 250`) | Adaptive (`1000` active / `1500` dirty / `8000` idle-clean) | Overrides Git SWR cache TTL in milliseconds |
| `AGY_STATUSLINE_SYNC_GIT` | `1`, `true` | `0` | Forces synchronous Git porcelain refresh instead of non-blocking SWR |
| `AGY_CLI_HIDE_ACCOUNT_INFO` | `1`, `true` | `0` | Hides active account alias/tier on Row 1 and hides the entire Row 2 multi-account Fleet Deck |
| `AGY_SWAP_DIR` | Directory path | `~/.gemini/agy-swap` | Overrides where read-only `config.json` and `accounts.json` are read from |
| `AGY_STATUSLINE_STATE_DIR` | Directory path | `$XDG_CACHE_HOME/agy-statusline` or `~/Library/Caches/agy-statusline` | Overrides where `swap-cache.bin`, ephemeral fleet quota cache, session duration/delta, and Git porcelain caches are written |
| `AGY_SETTINGS_PATH` | File path | `~/.gemini/antigravity-cli/settings.json` | Overrides which Antigravity CLI `settings.json` is inspected for `colorScheme` and edited by `install`/`uninstall` |
| `NO_COLOR` | Any non-empty value | unset | Disables all ANSI color and SGR blink output |

## Account aliases & privacy

- When `~/.gemini/agy-swap/config.json` defines `"aliases"`, short alias names take priority over the Google profile name in `accounts.json`.
- If an active email is not found in `agy-swap`, only the local part before `@` (clipped to 10 characters) is displayed — full email addresses are never printed.
- `agy-statusline` never reads `vault.json`, `oauth_creds.json`, or the OS Keychain, and `swap-cache.bin` stores only boolean secret availability alongside non-secret quota metadata.
