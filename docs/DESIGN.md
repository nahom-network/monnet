# monnet design system

monnet's interface follows a **Vercel-inspired, typeset-terminal-on-white-paper**
direction: near-white canvas, white hairline cards, obsidian ink, Geist Sans for
reading and Geist Mono for stamping labels and data. The system is deliberately
achromatic — the only functional accent is terminal green, and the only
decorative color is the thin spectrum gradient strip at the top of the content
area.

The source of truth in code is [`frontend/src/index.css`](../frontend/src/index.css)
(CSS custom properties, Tailwind v4 `@theme` mappings, font faces and chart/table
primitives). Shared primitives live in
[`frontend/src/components/ui`](../frontend/src/components/ui) and composite
components in [`frontend/src/components`](../frontend/src/components).

## Color tokens

| Token | Light | Dark | Role |
|-------|-------|------|------|
| Page canvas | `#fafafa` | `#111111` | App background and chart wells |
| Card surface | `#ffffff` | `#1b1b1b` | Cards, popovers, inputs, dialogs |
| Sidebar | `#ffffff` | `#171717` | Navigation rail |
| Hairline | `#ebebeb` | `#2f2f2f` | Borders, separators, chart grid lines |
| Strong hairline | `#d4d4d4` | `#454545` | Scrollbar thumb, hover crosshair, off switches |
| Ink / primary action | `#171717` | `#fafafa` | Headings, body text, filled buttons, active nav, download series |
| Primary foreground | `#ffffff` | `#171717` | Text/icons on primary fills |
| Muted text | `#666666` | `#a8a8a8` | Captions, helper text, column headers |
| Subtle/disabled | `#a8a8a8`–`#c9c9c9` | `#6b6b6b`–`#8f8f8f` | Placeholders, quiet icons, marks |
| Terminal green | `#297a3a` | `#5fd17a` | Live status dot, upload series, success check |
| Spectrum | `#00ff95 → #ffd000 → #ff1744 → #9500ff → #00e5ff` | same | 2px strip pinned above the page header |

Rules:

- Use `#171717` (foreground) for primary text and filled actions, never pure
  black for text. Pure `#000000` belongs only to raster/icon contrast edges.
- Depth comes from hairlines and canvas/card value shifts, **not** drop shadows.
- Do not introduce chromatic status colors. "Near cap", "Cap reached",
  "Paused" and "Limited mode" use inverted obsidian/white pills; success uses a
  terminal-green check or dot. Meaning is always also spelled out in words.
- The spectrum gradient appears only as the 2px strip at the top of the main
  column. Never fill buttons, cards or text with it.
- Chart series: download is `foreground` (obsidian in light, paper in dark);
  upload is terminal green. A 4.5% foreground tint fills the area under the
  live download line.

## Typography

Both families are bundled locally as variable WOFF2 fonts (SIL OFL 1.1) in
`frontend/src/assets/fonts`: `Geist-Variable.woff2` and
`GeistMono-Variable.woff2`.

| Role | Family | Size | Weight | Tracking / notes |
|------|--------|------|--------|------------------|
| Page title | Geist Sans | 25px | 450 | `-0.045em`, line-height 1 |
| Date / month selector | Geist Sans | 22px | 450 | `-0.04em` |
| Metric value | Geist Sans | 28–30px | 450 | `-0.04em`; mono variant at 20px for IPs |
| Card/section title | Geist Sans | 15px | 500 | `-0.015em` |
| Body / app name | Geist Sans | 13px | 400–500 | 1.35–1.5 line-height |
| Caption / description | Geist Sans | 11.5–12px | 400 | muted, relaxed leading |
| Eyebrow / column header | Geist Mono | 11px (10px sidebar) | 400–500 | uppercase, `0.071em` tracking |
| Micro labels (badges, ports, thresholds) | Geist Mono | 9–10px | 400–500 | uppercase or tabular |
| IP, paths, bytes, ranks, config values | Geist Mono | 10–13px | 400–500 | tabular numbers (`font-variant-numeric`) |

Rules:

- Geist Sans carries sentences, headings, metric values and control labels.
- Geist Mono owns labels, metadata, identifiers, ports/protocols, IP addresses,
  paths, byte figures, ranks and code-like values. Never set body prose in mono.
- Uppercase is reserved for eyebrows, column labels and tiny stamp-like metadata
  — not for regular buttons or page titles.
- Headline weights stay in the 400–450 band; avoid bold 600–700 headings. The
  body uses `font-feature-settings: "calt" 0, "rlig" 1, "ss11" 1` and
  `font-synthesis-weight: none`.

## Spacing and layout

- 4px base grid; practical steps: 4, 6, 8, 12, 16, 20, 24, 32px.
- Sidebar: fixed 232px, full height, hairline right border, brand row 68px
  matching the page header row.
- Page header: sticky, 68px tall, translucent canvas with `backdrop-blur`,
  hairline bottom border. Left: title + subtitle; right: status pill + Pause /
  Resume button.
- Main scroll area: `max-width: 1320px`, centered, `32px` horizontal padding,
  `24px` top / `40px` bottom padding.
- Vertical rhythm between page sections: 16px gap.
- Stat grids: 4 columns at `xl` (`>=1280px`), 2 columns below; 3 columns for
  Remote IPs stats at `md+`.
- Overview: stats → live chart (2/3) + cap card (1/3) → top apps + top IPs
  (two columns) at `xl`; single column below.
- Monthly: stats → daily chart (2/3) + cap card (1/3) → top IPs → applications.
- Settings: two-column masonry at `xl` (General + Collector health on the left;
  Data cap & history + About on the right); single column below.
- Minimum window is 1040×700; content must never require horizontal scrolling.
  Table-like rows use CSS grids with breakpoints at 1240px and 1100px that hide
  secondary columns (top IP in app rows, ports/share in remote rows) and fold
  key details into the secondary line.

## Shape and elevation

| Token | Value | Use |
|-------|-------|-----|
| Card / button / input radius | `6px` | Cards, rows, inputs, select trigger, dialog, toasts, buttons |
| Small radius | `4px` | Select items, port tags, threshold chips |
| Pill radius | `9999px` | Status pills, period toggle, appearance segmented control, progress bars, share bars |
| Progress bar | 6px track, fully rounded | Cap meter |
| Share bar | 4px track, fully rounded | Row share indicators |
| Spectrum strip | 2px | Top of main content column |

There are no drop shadows. Focus is shown with a 2px ring (`--ring` at 30–60%
opacity) plus a subtly darker border. Hover states shift surfaces to the
`--hover` token (`#fafafa` light / `#222222` dark).

## Component conventions

### Sidebar

- Brand row: monochrome pulse mark (black rounded square in light, white in dark)
  + lowercase `monnet` wordmark at 18px / weight 500 / `-0.035em`.
- Navigation split into mono eyebrow groups: `Monitor` (Overview, Daily report,
  Monthly usage, Remote IPs) and `System` (Settings). Items are 36px tall, 6px
  radius, 16px lucide icons at 1.75 stroke, 13px labels.
- Active item is inverted (`bg-primary` / `text-primary-foreground`). Inactive
  items are muted text that moves to hover surface + foreground on hover.
- Bottom: collector card (border hairline, `well` surface) with eyebrow
  `Collector`, compact status pill, short mode label and a muted explanatory
  note; beneath it a mono `vX.Y.Z` / `LOCAL-ONLY` footer.

### Page header and status

- 2px spectrum strip sits above the header, pinned to the top of the content
  column.
- Status pill: outlined white pill with a terminal-green dot when live/starting;
  inverted obsidian pill (with white dot) when paused or in limited mode.
- Pause button is a ghost outline button; when paused it becomes the filled
  primary **Resume** action with a play icon.

### Stat cards

- White card, hairline border, 6px radius, 16px padding, minimum height 108px.
- Layout: mono uppercase eyebrow with optional 14px quiet icon on the top row;
  large 28px value at the bottom; 12px muted caption underneath.
- IP addresses use the mono 20px value variant. The live-throughput card uses a
  two-line mono readout (`↓` download, `↑` upload) in place of a single value.

### Lists and rows

- Cards contain a header row (title + caption on the left, search, sort select
  and Export CSV on the right) then a mono column-header strip and hairline-
  separated rows.
- Application rows: mono rank (`01`), 32px monogram tile + app name + muted mono
  path, top remote IP with bytes (column hidden below 1240px and folded into the
  path line), a dedicated Domain column (`+N` when multiple domains map to the
  top IP, full list in the title), share bar + percent, download, upload, total.
  Total is 12px mono medium foreground; other figures are 11px mono muted.
- Remote rows: rank, mono IP with top app (`+N` when shared) below it, a
  dedicated Domain column, port/protocol tags (first two + `+N`),
  download/upload stack, share bar, total. Domain columns show `—` when no
  domain has been observed for the IP.
- Column resizing: every column header except `#` has a hairline drag handle on
  its right edge (highlighted on hover, 1px foreground while dragging).
  Dragging changes the relative column width while the table still fills the
  card; widths persist per table in `localStorage`. Double-click resets a column
  to its default. Narrow breakpoints remove hidden columns from the grid
  template as well as the DOM.
- Compact Overview/Monthly rows label `Domain` on its own line under the IP or
  beside `Top IP`, and top-IP stat cards show a separate `Domain` caption line
  (with `—` when absent) above app · bytes. Hover shifts the row to the hover
  surface without moving layout.
- Search inputs are 204–220px wide with a leading search icon. Sort selects use
  the shadcn Select primitive; CSV export uses an outline button with a download
  icon.

### Charts

- Both charts are hand-built SVG (no charting library), drawn inside a bordered
  **chart well** (`--well`, 6px radius, ~230px tall) with hairline horizontal
  grid lines at 0/33/66/100%.
- **Live throughput (90-second fixed timeline):** steps only lines for download
  (foreground, 1.75px) and upload (terminal green, 1.75px). New samples enter
  from the right; lines grow from the right edge over a fixed timeline. Empty or
  paused history shows a centered muted caption. Hover shows a vertical
  crosshair, 8px ringed dots on both series and a floating mono tooltip readout.
- **Monthly daily traffic:** stacked bars for each calendar day (download
  foreground, upload terminal green on top), top-rounded 1.5px corners, flat
  baseline, up to 16px wide. Labels at days 1 / 8 / 15 / 22 / last day. Hover
  highlights the day column and shows a tooltip with date, download, upload and
  total.
- Legend: two small dots (foreground = Download, green = Upload) with mono
  uppercase 10px labels, placed in the card header.

### Cap card

- Eyebrow `Monthly data cap` plus status pill (`Not set`, `On track`,
  `Near cap`, `Cap reached`). Warning/exceeded pills are inverted.
- Enabled state: 30px used value, mono percentage and `of X GB` on the right,
  6px progress bar with an 80% marker tick, two threshold chips (`80% alert` and
  `100% cap`), and a footer showing either remaining bytes or the overage with
  the selected period label.
- Disabled state: `No cap set`, explanatory copy and an outline button that
  takes the user to Settings.

### Settings

- Panels are bordered cards with a header block (eyebrow, 15px title,
  description) and hairline-separated rows.
- Toggle rows pair a label + muted description with a shadcn Switch on the right;
  the checked track uses `bg-primary` and the thumb inverts appropriately in dark
  mode.
- General includes a "Capture domain names" switch describing passive DNS /
  SNI / Host capture and local caching; turning it off hides cached domains and
  stops the capture backend. The Collector health panel shows a Domain capture
  status row (Active with terminal-green dot, Starting, Off, or inverted
  Unavailable pill) plus the backend mode and any capture error.
- Appearance uses the same pill segmented control as the Remote IPs period
  toggle: Light / Dark / System.
- Cap and retention rows use compact mono, right-aligned inputs with an outline
  Apply button. Inline feedback appears beneath the row: a hairline well with a
  terminal-green check for success, or a foreground warning triangle and darker
  border for validation errors.
- The database path sits in a read-only mono well. "Clear all history…" uses a
  bordered destructive button styled in monochrome and opens an AlertDialog
  with a dimmed, blurred backdrop and explicit Cancel / Clear history actions.
- Collector health shows status pill + mode, detail text, health/issue well,
  then Privileges and Privacy blocks. About lists version, platform, license,
  source URL and tech stack.

### Buttons, inputs, menus, toasts

- **Default/filled:** `bg-primary`, primary foreground, 6px radius, 13px weight
  500, 36px tall; hover 90% opacity.
- **Outline:** card surface, hairline border, foreground at 80%; hover moves to
  hover surface/foreground. Used for Pause, Previous/Today/Next, Apply, Export,
  Diagnostics.
- **Ghost:** text-only muted/foreground for "Daily report", "Remote IPs",
  "All remote IPs" links with arrow-up-right icons.
- **Destructive:** bordered monochrome card button; hover inverts to filled
  primary.
- **Inputs and selects:** 36px tall, hairline border, card surface, 13px text,
  muted mono placeholder; focus ring is 2px `--ring` at 30% plus a darker border.
- **Select menu:** card/popover surface, hairline border, 6px radius, max height
  bounded by available space, check mark on selected item, hover surface on
  active item.
- **Toasts (Sonner):** bottom-right, card surface, hairline border, 6px radius,
  no shadow, 13px message, muted description, terminal-green icon for success.
- **Empty and error states:** centered stack with a bordered 36px icon tile,
  13px title, muted 12px body (max ~44ch). Errors add an outline "Try again"
  button.

## Accessibility

- Text pairs are checked for contrast: muted copy uses `#666666` on white in
  light mode (not the lighter smoke tone), and `#a8a8a8` on `#1b1b1b` in dark.
- Status is never encoded by color alone: labels ("Paused", "Limited mode",
  "Near cap", "On track"), dots and numeric values accompany color.
- Controls are native buttons/inputs or Radix primitives with keyboard focus,
  visible focus rings, `aria-label`s on search/select controls and semantic
  headings/landmarks.
- Charts include `role="img"` with descriptive `aria-label`s; hover tooltips are
  supplementary — every value is also available as text elsewhere on the page.
- Motion is limited to 150ms fade/zoom on Radix overlays, 500ms width easing on
  the cap bar and skeleton pulse loading; no information depends on animation.
