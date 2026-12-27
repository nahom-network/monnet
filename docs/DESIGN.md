# NetPulse design system

NetPulse uses a paper/obsidian visual language: quiet off-white surfaces,
hairline borders, strong black-and-white hierarchy, a single terminal-green
functional accent, and a five-stop spectrum gradient used sparingly as the
signature flourish.

The source of truth in code is [`internal/ui/theme.go`](../internal/ui/theme.go)
and the token constants in [`internal/ui/widgets.go`](../internal/ui/widgets.go).

## Color tokens

| Token | Hex | Use |
|-------|-----|-----|
| Paper white | `#fafafa` | Page canvas, inner row surfaces, chart wells |
| Pure white | `#ffffff` | Cards, sidebar, inputs, secondary buttons |
| Hairline | `#ebebeb` | Card borders, separators, chart grid lines |
| Ash | `#c9c9c9` | Scrollbars, quiet dividers |
| Graphite | `#8f8f8f` | Placeholders |
| Stone | `#666666` | Secondary text/captions (light theme) |
| Charcoal | `#4d4d4d` | Tertiary metrics |
| Obsidian | `#171717` | Primary text, active navigation, primary buttons, download series |
| Carbon | `#000000` | Reserved for contrast edges |
| Terminal green | `#297a3a` | Live/healthy status, upload metrics, progress bars, focus signals |
| Solar edge | `#ffdc30` | Warning color in dark mode; adjacent to spectrum yellow |
| Spectrum | `#00ff95 → #ffd000 → #ff1744 → #9500ff → #00e5ff` | 3px strip at the top of the main content; signature accent only |
| Warning | `#8a5a00` | 80% cap threshold and limited-mode text in the light theme |
| Danger | `#d7002f` | 100% cap threshold, errors, destructive action in the light theme |

The **Dark** theme is the obsidian inversion: `#111111` canvas, `#171717`
sidebar, `#1b1b1b` cards, `#2f2f2f` hairlines, `#fafafa` type and primary
actions, `#5fd17a` terminal green, and `#ff5c77` danger.

Keep color usage functional:

- Green means live, uploaded, or on-track; do not use it as decoration.
- Spectrum gradient is a single accent line. Do not fill cards or text with it.
- Primary actions (selected nav, active segment, primary button) are obsidian
  with white text in the light theme, and inverted in the dark theme.
- Warnings use the warning token with a soft tinted background and hairline
  border; no neon fills.

## Typography

Type is **Geist Sans** and **Geist Mono** (SIL Open Font License 1.1, bundled in
`internal/assets/fonts`). The fonts are loaded by `uiTheme.Font`, including
Fyne's Bold → Geist SemiBold mapping. Fyne's symbol font is retained for UI
glyphs.

| Role | Size | Weight | Usage |
|------|------|--------|-------|
| Display / page title | 30px | SemiBold | Page header |
| Section heading | 18–24px | SemiBold | Card titles, day/month selectors |
| Eyebrow | 11px | SemiBold, uppercase | Stat card labels, `COLLECTOR`, `MONTHLY DATA CAP` |
| Body | 14–15px | Regular/SemiBold | Lists, controls, primary copy |
| Caption | 12px | Regular | Secondary text, paths, shares |
| Metric value | 22–28px | SemiBold | Stat cards |
| Monospace | 11–17px | Mono Regular/SemiBold | IP addresses, byte totals, rank numbers, port/IO figures |

Rules of thumb:

- Use the Sans family for sentences, headings, and app names.
- Use Mono for machine identifiers (IPs, ports, paths where compact) and
  tabular values such as byte totals and ranks.
- Uppercase belongs to eyebrows only, not to buttons or headings.
- Negative tracking from the original token spec is approximated by using
  SemiBold at large sizes; Fyne `canvas.Text` does not expose letter spacing.

## Shape and spacing

| Token | Value | Use |
|-------|-------|-----|
| Card radius | 6px | Cards, row cards, chart panels, inputs, buttons |
| Bar radius | 2px | Progress and usage bars |
| Pill radius | 9999px | Status and mode pills |
| Card padding | 16px | Standard card interior |
| Row padding | 12px vertical, 14–16px horizontal | List and ranking rows |
| Page padding | 24px top, 32px sides/bottom | Scroll content around page sections |
| Element gap | 8–12px | VBox/HBox spacing, section rhythm |
| Sidebar width | 230px | Fixed nav rail with 1px hairline edge |

Stacking and depth come from hairline borders and paper/white contrast, not
heavy shadows. Charts sit in a `#fafafa` well inside a white card.

## Component conventions

- **Sidebar:** icon + wordmark at top, navigation with 20px icons in active
  black / inactive plain states, collector card pinned above the version line.
- **Header:** 3px spectrum strip above a 30px page title, 13px muted subtitle,
  right-aligned white Pause button and pill status badge. A 1px hairline
  separates it from content.
- **Stat cards:** uppercase eyebrow, large metric, caption; values are obsidian
  except upload/live (green), download (obsidian), and top remote IP (mono).
- **Ranking rows:** mono rank `01…`, semibold app or IP, one muted detail line
  ending in a share or protocol summary, right-aligned mono total with compact
  ↓/↑ figures, and a 6px rounded usage bar.
- **Charts:** white card, paper chart well, hairline grid, black download
  series and terminal-green upload series. Month bars have 2px top corners.
- **Banners:** limited mode uses a soft warning tint with hairline border; the
  healthy overview uses a faint terminal-green tint carrying the local-only
  privacy note.
- **Buttons:** primary = obsidian fill/white text; secondary = white surface,
  obsidian text, subtle hairline; destructive = danger tint; low-importance
  icon/text buttons for tertiary row actions.
- **Pills:** full radius, 11px SemiBold; Live = green tint, Limited/Paused =
  warning tint, Starting = neutral tint.

## Accessibility notes

- Text and background pairs are chosen for readable contrast; captions are
  stone `#666666` on white, not smoke, for body-size legibility.
- Do not encode meaning by color alone: statuses include text labels, charts
  include legends and numeric totals, and limited mode is spelled out in words.
- All interactive controls are standard Fyne widgets with keyboard focus and
  screen-reader semantics; custom canvas widgets are decorative or paired with
  text summaries.
