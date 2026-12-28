# Design tokens

Values live only in **`frontend/src/style.css`** (`@theme static`, light overrides under
`:root[data-theme="light"]`). `--color-*: initial` removes Tailwind's palette, so only tokens compile.
This page says which token to pick; the values are in the file and in Storybook.

`frontend/src/shared/ui/tokens.test.ts` checks: every colour flips between themes (except
`on-solid`, `on-primary`, `avatar-*`), names are kebab-case, z-index layers stay in order, and text
pairs reach WCAG contrast (4.5:1 for text, 3:1 for `fg-subtle` hints). Known gaps are listed there
and can't get worse.

## Naming
kebab-case and semantic (role, not value): `bg-canvas`, `text-fg-muted`, `border-line`. No hue names
outside the domain sets (`macro-*`, `chart-*`). Themes swap values, never class names, so no `dark:`
(lint). A missing token goes into `style.css` in the same change; the test then covers it.

## Colour roles
| Token | Use |
|---|---|
| `canvas` | page background |
| `surface` | card, panel, sidebar, dialog |
| `surface-2` | input, raised or secondary button |
| `surface-3` | hover, pressed, selected row |
| `overlay` | scrim behind dialog or sheet |
| `line` / `line-strong` | default border / input border, emphasised divider |
| `fg` | primary text, icons |
| `fg-muted` | secondary text, labels, overlines |
| `fg-subtle` | placeholders, hints, disabled: never text you have to read |
| `fg-inverse` | text on `fg`- or `danger`-filled surfaces |
| `on-solid` | text on a solid semantic or accent fill |
| `primary` / `on-primary` | primary button fill / its text |
| `thumb` | selected segment of a SegmentedControl |
| `accent` | focus ring, selection, active, links, progress |
| `success`, `warn`, `danger`, `info` | done or +progress, stale or over target, destructive or error, neutral notice |
| `warn-fill` | over-target part of a bar; light mode's `warn` is dark enough for text and reads brown as a fill |
| `*-soft` | tinted background for badges and banners; text on it uses the solid token (`bg-success-soft text-success`) |
| `rest-wait` / `rest-near` | gym rest clock before 2:00; after it uses `success` |
| `macro-*`, `chart-1..5`, `chart-grid`, `chart-text` | macros and chart series (via `shared/chart/theme.ts`) |
| `avatar-a` / `avatar-b` | Avatar gradient when there's no photo; same in both themes |

## Type
Plus Jakarta Sans, weights 400, 500, 600 only. Numbers are `tabular-nums`.
| Utility | Use |
|---|---|
| `text-2xs` | micro meta, chart ticks |
| `text-xs` | labels, overlines, badges |
| `text-sm` | desktop body, rows, buttons, inputs at `lg` |
| `text-base` | mobile body, inputs below `lg` (stops iOS zoom) |
| `text-lg` | section or card title |
| `text-xl` | page title (`font-semibold tracking-tight`) |
| `text-display` | big logging numbers |

Overline: `text-xs font-semibold uppercase tracking-wide text-fg-muted`.

## Spacing, radius, elevation
- Tailwind's 4px scale. Named sizes: `touch` (every mobile control), `row` (desktop row and control
  height), `control-sm`, `sidenav`, `content` (desktop column), `content-wide` (route meta `wide`),
  `content-fill` (route meta `fill`: a full-screen workspace, the window's height and the width
  beside the side nav, centred in that space; the page scrolls its own panels).
- `rounded-control` (buttons, inputs, chips), `rounded-card` (cards, list groups, popovers),
  `rounded-dialog` (dialogs, sheet top corners), `rounded-full` (pills, toggles, avatars).
- Flat by default: surfaces separate by colour step and `line`. `shadow-thumb` (segmented
  selection), `shadow-raised` (dropdowns, popovers, sticky bars), `shadow-overlay` (dialogs, sheets,
  toasts).

## Motion
- `duration-100` hover and press, `duration-150` state change, `duration-250` enter and exit (lint
  allows only these; a deliberate exception gets an inline disable with its reason). `ease-out` in
  and out, never `ease-in`. A global rule clamps everything under reduced motion.
- `pressable` on button-like controls (`Button`, `IconButton`, `NumberField` steppers): shrinks to 0.97
  while held, not when disabled or under reduced motion. It replaces `transition-colors duration-100`.
- Toasts animate with keyframe tokens (`animate-toast-*`), because Reka waits for the exit
  animation before unmounting.
- Slide-in panels (nav `Drawer`, `Overlay` as a sheet) use `createSlideOver`: `drawerEase`
  (`cubic-bezier(0.32, 0.72, 0, 1)`) from a tap, a velocity-carrying spring after a flick, a fade
  under reduced motion. Their durations and swipe thresholds are the `drawer` and `sheet` knobs.
- JS motion (motion-v, `shared/ui/` only) takes springs from `shared/ui/motion.ts`, declared with
  `tunable(...)`: add `?tune` to a URL in `npm run dev` for live sliders, then "Copy values" into the
  defaults. `<MotionConfig reduced-motion="user">` in `App.vue` covers JS motion.
- Springs have no bounce, with two deliberate exceptions for small parts that answer a tap in place.
  Both animate transform only, and both switch instantly under reduced motion:
  - `Toggle`: the thumb squashes while held (120ms), then springs across (250ms, bounce 0.25) while it
    wobbles back to round (100ms, bounce 0.1). `toggle` knobs.
  - `IconSwap`: the old icon shrinks to nothing (80ms), then the new one pops in (180ms, bounce 0.3).
    Scale only, no fade and no overlap. `iconSwap` knobs.

## Layers and layout
- z-index utilities only: `z-raised` < `z-nav` < `z-overlay` < `z-popover` < `z-toast`.
- `pt-safe`, `pb-safe`, `px-safe` for safe areas; `pb-above-tabbar`, `bottom-above-tabbar`,
  `bottom-at-tabbar` for things that sit above the bottom edge.
- The layout breakpoint is `lg` (64rem) only.
