# Primitives

The shared components live in `frontend/src/shared/ui/`, one per file, exported from
`shared/ui/index.ts`. Props and states are in each component's types and its Storybook stories
(`npm run storybook` in `frontend/`). This page covers which component to use, and the rules the code
can't show.

Checked by tests: every component is exported and rendered by a story
(`src/conventions.test.ts`), and every story renders and passes axe in `vitest run`.

## Conventions
- `size` is `sm | md | lg`, default `md`. `md` is touch-sized below `lg` and compact at `lg` and up.
  `sm` is desktop-dense, for toolbars and table rows only: never in mobile-first flows.
- Tones are `neutral | accent | success | warn | danger | info`.
- Native elements first (`<button>`, `<input>`, `<select>`). Reka UI supplies behaviour only (focus,
  ARIA, keyboard, portals, positioning) where it adds something. Pages never import Reka, motion-v or dnd-kit
  (lint).
- A disabled primitive sets `disabled` or `aria-disabled`: dimming alone isn't enough.

## Library-backed vs ours

| Primitive | Built on | Notes |
|---|---|---|
| `Overlay` (Dialog/Sheet) | Reka `Dialog*` + motion-v | Sheet slide via `createSlideOver` + `useSlideStyles`; drag handle and swipe-to-close are ours |
| `Toast` | Reka `Toast*` | The `toast.push` API is ours |
| `Toggle`, `Checkbox` | Reka `Switch*`, `Checkbox*` | |
| `SegmentedControl` | Reka `ToggleGroup*` | |
| `FilterInput` | Reka `Popover*` | A real input; a mirror behind it draws the coloured text |
| `TilePicker` | ours | Pick one picture from a small grid; the slot draws each tile, `label` names it |
| `RangeCalendar` | Reka `RangeCalendar*` | Days outside `min`/`max` are greyed out with the reason on hover. Put it in a `Popover` |
| `NumberField` | Reka `NumberField*` | |
| `Combobox`, `Menu`, `DropdownMenu` | Reka `Combobox*`, `DropdownMenu*` | Popover at every width. `Combobox` with `creatable` also offers what was typed as a new entry |
| `Peek` | `Popover` | Details about a bar: hover, or tap / Enter. `hover-only` inside a row that is a button |
| `Select` | native `<select>` | The OS picker wins on mobile |
| `WeekCarousel`, `SlidingHighlight` | motion-v | |
| `Drawer` | Reka `Dialog*` + motion-v | Slide via `createSlideOver` + `useSlideStyles` |
| `Sortable`, `SortableItem` | dnd-kit (`@dnd-kit/vue`) | Drag to reorder a list or grid: mouse drag, long-press on touch, the others slide aside live. `as-child` makes a `ListRow` the item; `variant="row"` for rows sharing one card (solid lift, dashed hole left behind), default `card` lifts with a shadow, `plain` only scales (style the lifted look yourself from the slot's `dragging`). `handle` (a selector) limits pick-up to one part, for items with a `Sortable` or controls inside. Items that differ a lot in height should fold to equal rows while one is held (`held` event, `position` slot prop; the routine page's `useFoldWhileDragging`): dnd-kit swaps a short and a tall item back and forth. Pointer only: pair it with a Move up/down menu for keyboard and screen readers |
| `ReorderList` | `Sortable` + `ListRow` | Rows that drag to reorder and tap open in place. The open panel always has Move up/down (the keyboard path), then `#panel` content and `#actions`. Use it instead of wiring `Sortable` rows, an expand state and a reorder menu by hand |
| everything else | ours | Plain Vue + tokens |

## Choosing
- **Button:** one `primary` per view or dialog. `secondary` for everything else, `ghost` for
  toolbars and Cancel, `danger` for a destructive action in a list or form, `danger-solid` only for
  the confirm button of a destructive confirm dialog. Mobile primary CTA = `size="lg" block` at the
  bottom of the content; on desktop the same button sits inline, right-aligned. `done` confirms a
  save in place (success tint + check, `done-label` says what happened): hold it ~650ms, then close or
  move on (`useSavedFlash().hold`). On a page that stays open it shows for 1.5s (`flash`).
  `quiet-done` tints only the check, for a secondary control whose result shows elsewhere (gym Switch).
  `loading` makes the button inert at once, but the spinner shows only after 200ms and then stays at
  least 400ms, so a fast save goes straight to done. Keep the slot's label the same throughout:
  swapping it for "Saving…" or "Saved" yourself brings back the jump this timing avoids. Put an icon
  in `#icon-left` so the spinner takes its place; `compact-label` shows only that icon below `sm`.
- **IconButton:** icon-only actions. `label` is required (it is the accessible name).
- **Toggle vs Checkbox:** Toggle for settings that apply at once, Checkbox for selection or
  completion in lists.
- **SegmentedControl:** 2–5 mutually exclusive options.
- **FilterInput:** a list's search box when rows can also be filtered by typed `key:value` filters
  (`high:protein`). `SearchList` uses it when given `filters`.
- **Card:** no cards inside cards; inside one, use `List` dividers or a `Section`. `class` lands on
  the outer element, so layout classes go on your own wrapper inside.
- **CoverCard:** a picture with a title and subtitle under it, for a grid of things that have cover
  art (media, restaurants). `Card` is for a padded surface with content. Buttons go in `#actions`
  (over the cover) or `#footer`, never in the other slots, which are inside the link. Omit `to` for
  a preview that isn't a link.
- **Inline text link:** a link inside a sentence is a plain `router-link` in `text-fg` with an
  always-on `decoration-line-strong` underline, never accent-blue text.
- **ListRow:** `#trailing` is inside the row's main element, so passive content only. Per-row
  actions go in `#end` (visible at every width). `#actions` is desktop hover/focus only and always
  needs an `#end` or Menu equivalent. A clickable row never holds a button in `#trailing`.
- **Overlay:** `auto` is a Sheet below `lg` and a centred Dialog above. Open dialogs through
  `dialogManager` (`composables/dialog/useDialog.ts`: `confirm()`, `custom()`); `confirm()` with
  `tone: "danger"` gets a `danger-solid` confirm. `tall` fixes the sheet at 90dvh for content that
  grows while it's open (search results), so the sheet doesn't jump. A `custom()` opened right after
  another resolves slides in as the same overlay's next page. Import its component statically: a lazy
  one is empty on first open, so the sheet collapses for a moment.
- **Toast:** for failed or undoable actions, never for load errors (those are `ErrorState`). Pass
  `action` for Undo. Prefer inline feedback where the action happened; a toast is for what can't be
  shown inline. Placement: bottom of the screen on mobile (thumb reach for Undo/Retry and the swipe
  down), bottom-right on desktop. On mobile, a toast that would cover the button just tapped sits above
  it, so a failed save can be retried at once.
- **Saved feedback:** a plain save never toasts. `useSavedFlash()` confirms where the save happened and
  reads the message out: `Button done` for the button that saved, `ListRow saved` for a row that was
  added or changed, `SavedNote` when the control can't show it itself (a menu item). When the result
  is already the confirmation (a dialog closes on the new row, a page shows the new state), only call
  `announce(message)`, since a screen reader doesn't see it. A success toast is for a result that is
  nowhere on screen: a delete, an import, signing in or out, a password change.
- **Undo:** a delete that today's API can put back exactly (date, order, amounts, links) goes at once,
  with an Undo toast and no confirm. If anything would be lost, offer no Undo and
  confirm before deleting more than one easily re-entered row.
- **States:** `Skeleton`/`SkeletonList` for first loads (with `useDelayedFlag` so fast loads never
  flash), `EmptyState` with the action that fills it, `ErrorState` with Retry (the raw message only
  in its details), `PendingSave`/ListRow `pending` for optimistic rows.
- **Page:** wraps every page. Sub-pages and module roots share its header; routes without one get
  the old mobile top bar only with `meta.topBar`.
- **Chart:** `shared/chart/Chart.vue` with `chartTheme()` called inside a `computed`, so it
  re-colours on theme change.
- **Menu vs DropdownMenu:** `Menu` takes an `items` array for an overflow menu: plain items, or
  groups (`{ label?, items }`) with a line between them. Label a group only when its items don't
  explain themselves ("Move to" above a list of names).
  `DropdownMenu` + `MenuAction`/`MenuLabel`/`MenuSeparator`/`MenuRadioGroup` for anything richer
  (the account menu). `MenuDisclosure` keeps rarely used rows behind one row and grows the menu in
  place (the gym's "Other plans"). `MenuSub` grows a panel of more rows out of
  the highlighted row, in one outline (`sproutPath.ts`, not tied to menus); wrap the menu's rows in `MenuPages` so a phone slides to them instead.
- **WeekCarousel:** pass neighbour weeks built without fetching, decide where a week lands with
  `weekLandingOffset`, and keep it mounted while a week loads. A swipe never selects a day.
- **ProgressBar vs ProgressRing:** a bar for a value against a target inside a row or card
  (habits, macros, % of a goal), with a `label` that reads the numbers; the ring for a compact count
  beside a title. `tone="success"` once the target is met.
- **Disclosure:** secondary detail a reader rarely needs (an explainer, a list behind a chart), or
  set-once form fields (`flush`). Opens with `Collapse`.
  Never for content someone needs to act.
- **Reveal:** wrap a `v-if` follow-up step (the next fields after Next) so it fades up in place.
  `swap` for `v-if`/`v-else` children that replace each other in one card (summary ↔ form); give
  each child a `key`. In a list, put the `v-for` on `Reveal` so each row swaps with its own form. A
  swap that removes the focused control moves focus into the new content on desktop; on a phone it
  doesn't, so the keyboard stays down. A follow-up leaves focus on the choice that opened it.
  Not for data loading (that's `Skeleton`) or overlays.
- **Collapse:** `:open` content behind a toggle that is big enough to shove what's below it (a
  chart under "Show progression"). The height eases open over 250ms (the `grid-rows-[0fr]` →
  `[1fr]` trick, works in iOS Safari) instead of jumping, and the content mounts on first open.
  `follow` scrolls along while it grows, so opening and bringing it into view are one motion (never a
  scroll after it). Content inside shouldn't animate in on its own (a chart: no Chart.js intro).
  Small follow-ups use `Reveal`.
- **Drawer:** one `createSlideOver` per drawer, usually at module level. The swipe that opens it from
  anywhere on the page is in `shared/nav/mobile/useDrawerGesture.ts`.
- **Slide-in panels and swipes:** `useSlideStyles(panel, edge)` (`slideOver.ts`) gives a panel its
  offset, its opacity and the scrim's. Swipe release logic (speed tracking and the fling-or-share
  decision) for the drawer, sheet and toast is in `shared/ui/swipe.ts`; each keeps its own event wiring.

## Patterns without a primitive
- **Radio cards, ratings, day pickers:** a `<fieldset>` of styled `<label>`s around `sr-only`
  native radios (`has-checked:`, `has-focus-visible:`), with an inline lint disable that says so.

## Not primitives (on purpose)
Domain components (`NumberSlider`, `MacroBar(s)`, `MealCard`, `RoomCard`, `WorkoutActivityGraph`…)
stay in their module, built from primitives and tokens. Promote one to `shared/` when a second
module needs it.
