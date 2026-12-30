# API Client design system

A dark-first interface for a developer tool: a request client, a load-test runner and an MCP client. Warm charcoal grounds with a burnt orange accent, while keeping the layout conventions (sidebar, tabs, request/response split) that people already know from those tools.

This system was built from scratch for this project's screen designs, not converted from an existing codebase. It covers what the app uses today: colors, type, spacing, radius, layout sizes and its components. Extend it as new screens need new pieces, rather than inventing tokens ahead of need.

## Principles

- **Status is never color alone.** Every success, warning or danger state pairs its color with a text label or icon — colorblind users and screenshots both depend on it.
- **Dark first, light derived.** The dark theme is the primary surface for long work sessions. The light theme reuses the same roles with the same contrast ratios, not just inverted lightness.
- **Monospace for anything a developer copies.** URLs, headers, JSON, IDs and code snippets always render in the mono family, so they're unambiguous and easy to scan.
- **Warm, not loud.** One accent color, used sparingly: the primary action, checked boxes, variables and focus. Status colors (success/warning/danger/info) are separate from the accent so they never compete with it.

## Color

Colors are organized by role, not by hue, so a screen is built from what each color *means* (`surface`, `accent`, `method-get`) rather than a specific hex. Every theme shares the same token names; only the values differ.

Two palettes (sets of colours) come with the app, Wayfare's own: `dark` and `light`, warm, with the burnt orange accent. Every other theme is an extension that the user installs, a JSON file with the same roles (`docs/themes.md`); those in the catalogue are in `extensions/theme/`. The roles stay the same in each, so a screen built from tokens works in all of them. Check a new screen in a theme that is far from Wayfare's own too: PyCharm Dark has a `surface` much lighter than its `well`, and Spotify Dark a black `ground`.

- **Grounds:** `ground` → `surface` → `raised` is the back-to-front stack — page background, then panels, then cards and menus on top of those. The work area has two tones in every theme: `pane`, a tint of the sidebar's `surface`, for the request side (selected tab, URL row, request editor), and `well` for the response: darker than `pane` in the dark themes, white in the light.
- **Borders:** `border` for ordinary hairlines, `border-strong` for inputs and anything that needs to read clearly against its surface.
- **Text:** `text` (primary), `text-soft` (a step quieter, beside it), `text-muted` (secondary — labels, metadata), `text-faint` (tertiary — timestamps, disabled copy).
- **Accent:** `accent` is the one color for what is active, and each theme picks its own: primary buttons, checked boxes, `{{variables}}`, focus rings and the divider being dragged. `accent-ink` is the text color to use *on* a solid accent background. `accent-wash` is a tinted background for things like variable chips.
- **Brand:** `brand` is Wayfare's own orange, which stays the same in every theme, as the method colors do: the values in a URL's query.
- **Status:** `success`, `warning`, `danger`, `info` — used for request results, test results and rate-limit findings. Always shown with a label ("200 OK", not just a green dot).
- **Timing:** `timing-dns/tcp/tls/waiting/download`, one hue for each phase of a send, in the order browser tools have made familiar. Each bar has its phase name and time beside it.
- **Request methods:** `method-get/post/put/patch/delete/options` — a fixed color per HTTP method, used for method tags in the sidebar, tabs and the URL bar, so a method is recognizable by color before you read the word.

## Typography

Inter for interface text, JetBrains Mono for anything technical. Both are bundled with the app through `@fontsource`, so no network is needed.

Three groups: **Display** (page titles, section headings, card headings), **Text** (body copy at three weights/sizes, plus an uppercase `label` style for section headers like "COLLECTIONS", and a quieter `label-sm` for headings inside menus), and **Code** (two mono sizes for snippets and inline values like header text).

## Spacing & radius

A 4px-based spacing scale (`space-1` through `space-8`) and five radius steps, plus two insets for a corner inside a border. `radius-xs` is only for a highlight inside a field. Compact controls (tags, inputs) use `radius-sm`/`radius-md`; cards and panels use `radius-lg`; pills and status dots use `radius-full`.

## Layout

The window is dense: it favors seeing more of a request and its response over roomy controls.

| region | size |
| --- | --- |
| Window | at least 960 × 600 |
| Top bar | 37px, 36px inside its bottom border, with 88px of left padding on macOS for the native window buttons (16px elsewhere), so the 26px search field and environment picker have 5px above and below; the field is in the middle of the window, moving left only where the right side needs the room (Windows and Linux near the minimum width); it is the window's title bar; the environment picker sits beside Settings, then on Windows and Linux minimise, maximise and close, each 46px wide and the bar's height, close turning `danger` on hover; while a protected environment is in use, a 2px `danger` line runs along its bottom edge, over the border, so nothing moves |
| Sidebar | 257px, resizable from 180px to 480px |
| Sidebar rows | saved requests and folders are 26px with `radius-sm`; the tools pinned to the bottom are 32px, full width and square, in `type-small`, with 14px icons at 70%. The Environments row ends with a live dot while one is in use: 6px of `success` at 45%, named in its tooltip. The MCP server has a row above it only while it is enabled in Extensions, with the same dot while the server is on, or one in full `warning` if it could not start. A `border` line separates one tool from the next. Under the pointer a row takes `selected` at 60% |
| Request tab bar | 34px; when its tabs overflow, it scrolls sideways with no scrollbar (`scrollbar-none`): by trackpad, wheel, the arrow keys, or dragging a tab to an end. Before Save, "11 tabs" then says how many are open, and lists them |
| Breadcrumb | 20px row of `small` text, 8px above it: collection > folder > request (for a tab not saved yet, where it would go), the request in `text` and the rest in `text-faint`, then who last modified it |
| URL row | 36px field and button, 8px above and 12px around the rest. The field is 34px inside its border: the highlighted copy of the URL drawn under the input takes that as its line height, so its text sits exactly where the input's does |
| Request and response panes | about half each, resizable, at least 280px |
| Section tab rows | 34px like the request tab bar, above the request and the response; on `surface`, ruled off below by a soft hairline (`Bar`'s `soft`), as the console's header and the bar above a response body are |
| Request and runner tabs | as wide as what they hold, up to 196px (a New Request tab and 40% more); a longer name fades out over its last 12px |
| Closed table (Params, Headers, Environments) and runner tables | 28px header, 30px rows (`h-cell`) |
| Method column | `MethodTag` widths, so methods line up: 40px in a list row (sidebar, history, command palette), 52px in a runner table |
| Window controls | on Windows and Linux, 46px wide each, the width of Windows' own caption buttons |
| Runner pages | a main column of at least 340px with a panel beside it; the body at least 360px tall (320px on the live page, under its figures), scrolling below that. On the live and results pages, narrower than 896px (`4xl`), the panel goes under the table, each 400px tall. In `runner/layout.ts`. The live page's progress bar gives each iteration its own row, so a request keeps its column: at most 20 columns, an iteration longer than that split into equal rows, and at most 6 rows, past which iterations sit side by side; segments 10px high in one row, 6px once stacked; 4px more space between iterations where one takes several rows or shares one. A run needing more than 80 columns has one row instead, each segment standing for several requests in a row, in the tone of the worst of them. In `lib/progressGrid.ts` |
| Console | under the work area, as wide as it, beside the sidebar, which runs down to the status bar, on `pane`; under a horizontal `Splitter`, ruled off by a `border` hairline of its own (`Bar`'s `top` edge), which fades with it: 220px, at least 120px, the work area above (its tab bar included) keeping 300px. A 34px header (`h-bar`), ruled off by a `soft` hairline: the 14px terminal icon of the status bar's Console button, 8px before "Console" in `label`, both `text-muted`; a `search` filter of 224px that gives up width first (to 96px), All/Requests/Logs/Errors as a grouped `Segmented` (`sm`), the count of requests in `small` `text-faint`, then, if any, a faint "·" and "3 errors" in `danger` (the rows the Errors filter shows), Clear and close as ghost buttons. Rows are one line of `code-dense` each with 1px above and below, 18px (a script's line grows as it wraps): the time in `text-faint`, on a 24-hour clock to the millisecond (14:02:11.204, the same length in every locale, never wrapped; 88px), then for a request a `Disclosure` with its `MethodTag` (`sm`, `dense`) and URL, then who sent it as a `dense` `Pill` ("You" in `muted`; the agent's name, or "MCP" if it gave none, in `accent`, cut at 160px), then, if tests ran, their count as a `CountChip` ("3/4", tinted as the response's Tests tab is), and its status line (in its status tone), time and size (64px each, `text-muted`), or a failure's title in `danger`, the whole send (its row and what it opens to) on `danger-tint` (`rowMark('failed')`, as a run's failed step); for a script's line its level (40px; `warn` in `warning`, `error` in `danger`, others `text-faint`), the script (48px, `text-faint`) and the text in `text-muted`, wrapped. Every request opens, and shows, for each request that went on the wire, a Request and a Response box (`Card`, `field`, 8px across and 4px down inside), indented 124px, under the method, each titled by a `Disclosure` that folds it on its own: the Request starts open, the Response folded, as it can be long. A box holds the message in `code-sm`: its first line, then a line for each header, its name in `info` (as a JSON key), `: ` in `text-faint` and its value in `text-muted`; then, under a `Separator`, the body laid out for its Content-Type (`layOut`) in a read-only `dense` `CodeEditor`, which colours it; Copy Request and Copy Response give the message as it was sent. There is no Response for a request that got no answer, and a send that never went shows a Request of its method, URL and body. Then, if tests ran, "Tests" in `label` `text-muted` over a dense `TestRow` for each (the Tests tab's check or cross and name, in `code-dense`, a failure's reason under it in `danger`). A failed send ends with why: its title in `label` and its message in `small`, both `danger`, and the technical detail in `code-sm` `text-muted` |
| Status bar | 26px: unsaved or saved on the left; on the right, how many stored cookies go with the request, if any, as a button that opens them in a Modal, then an update of the app, if there is one (`Update Available` or `Update Ready` on `accent`, a 64px `Track` in `accent` with the percentage while it downloads, or `Update Failed` in `warning`), as a button that opens About, then Console (a 14px terminal icon and the word), which shows or hides the console. While TLS certificates are not verified, a `warning` button on the left says so and opens that setting |

## Iconography

Icons are soft and rounded, never edgy. Every one comes from `design-system/icons/Icon`, which holds [Lucide](https://lucide.dev) (ISC) shapes as a 1.5px line on a 24 grid with round ends and joins, drawn in `currentColor` so they inherit `text` or `text-muted`. Ticks, crosses and the warning triangle (`CheckBold`, `CloseBold`, `WarningBold`) use 2.25px so they stay clear when small; Play, Stop and dots are filled. Sizes: `xs` 12px, `sm` 14px, `md` 16px, `lg` 20px; colour and motion only through `class`. To add one, copy its shapes from the `lucide-static` package into `Icon.tsx` (circles and rects as paths); no package is installed. `Dropdown`, `Modal`, `Tabs` and `ContextMenu` take an `IconName` for their `icon`. The logo is the one inline SVG.

## Motion

Short, and only where it shows what has changed. Everything takes `--motion` (120ms), and nothing moves when the system asks for reduced motion or the user turns Animations off in Settings: `motion-safe:` and `motion-reduce:` cover both, so use them for anything that moves.

- Hover and selection colours ease in on buttons and folders, but not in menus and dropdown lists.
- Menus and dropdown lists fade in from 4px above (`animate-pop`); a menu that opens upward, from a button at the window's foot, slides up from 8px below (`animate-slide-up`); dialogs fade in and grow from 97%, over a fading scrim (`animate-dialog`, `animate-fade`).
- A folder's arrow turns and its requests grow into place (`expand`), or fold away before it closes (`collapse`); a click while they fold grows them back from where they are. History days do the same.
- The console fades in once its room is made (`fadeIn`), and out where it is before its room goes (`fadeOut`); opened again while it fades out, it fades back from where it is. Only its opacity changes, so the work area is laid out once each way. It is built once and kept while closed, laid out but unseen (`visibility`, not `display`), so opening it lays out nothing but the work area (`console/ConsoleDrawer.tsx`).
- A fresh response's body data (its bar and the body) reveals with a fade (`animate-reveal`), after the status line and the timing chart.
- "Saved" and the copy tick fade in (`animate-fade`).
- While a request is out, a 2px `accent` line runs along the top of the response pane (`animate-progress`) and a spinner sits beside "Sending…". The line waits a beat, so that a quick answer does not flash it.
- The timing chart (on unless turned off under Appearance in Settings, when neither it nor the chevron that puts it away is drawn, and the body follows the status line at once) always has all five rows. While a request is out, and for a phase a send did not have, a row is dimmed to 40% with a centred dot for its time.
- A response that has just come in fades in, the status line first (`animate-fade`) and the body once the timing chart is in, or straight after if the chart is put away (`animate-fade-late`), and its timing rows light up one after another, in the order of the phases: the name from dimmed (`animate-undim`), the bar and time fading in (`animate-reveal`) as the dot goes (`animate-leave`). One already there appears at once.
- The top bar's search field grows to both sides and drops 4px over twice `--motion` (`duration-grow`), as a change of size looks like a jump at 120ms. Its box starts to fade in around it a moment later (`animate-fade-around`), and both end together.
- Settings opened at one setting blinks its row twice in an `accent` tint (`animate-blink`), then leaves it on `selected`.
- Closing is instant, but for the top bar's search field, which shrinks back as it grew, once its list is gone. Switching tabs and dragging a divider never animate.

## Assets

The logo is a mark (an arc over a dot: a reduced ping) and the wordmark WAYFARE in Oswald 600, letter-spaced.

- **In the app:** use `Logo`. The arc and wordmark take `text`, the dot takes `accent`, so it works in every theme. The wordmark is a path, so Oswald is not bundled. `large` is for the head of a page, as in About.
- **Empty response:** `Logo faded` — the mark alone, large, all in `text` at 15% — sits above the message before a request has been sent, and when a response has no body.
- **Failed send:** no logo. A `danger` warning sign in a tinted circle, a `body-strong` title, what happened in `text-muted`, the technical reason in a `well`-like box in `code-sm`, then buttons: Try again, and the setting that bears on it.
- **App icon:** the mark in its own colours (arc `#2B1709`, dot `#CC7744`) on a `#EEE9E3` tile. The sources are `build/appicon.png` (Windows, Linux, older macOS) and `build/appicon.icon` (current macOS); after changing them run `wails3 task common:generate:icons`.
- **Tool icons:** each of Wayfare's tools has a picture, shown in an `IconBadge` in Extensions: a rounded tile in a colour of the tool's own (blue for the MCP server, graphite for the command line tool), lit from the top left, with a cream drawing and one small orange light. It is the same in every theme. A tool of the catalogue keeps it in its folder there, as a theme does (`extensions/tool/wayfare-cli/icon.webp`), so a new one reaches the released apps too; until the catalogue is read, the line icon stands in its place. The MCP server is part of the app and not in the catalogue, so its picture is built in, as an SVG (`frontend/src/extensions/icons/mcp-server.svg`). Menus, bars and dialog titles keep the line icon, as the picture blurs at 16px.
- **Theme icons:** each theme of the catalogue has a sticker, a free shape with a cut-out edge on a transparent background, with no tile, so that it is never taken for a tool. It shows a simple drawing of our own that calls to mind what the theme is named after (joined notes, PC over a cursor line, sound bars), never the product's logo, which belongs to its owner. The dark and the light theme of one product share the drawing: the dark one has a black edge and deeper colours, the light one a white edge and brighter ones. The theme guide says how to draw one (`docs/themes.md`, "The style of the catalogue"). Each is a WebP of 128×128px, `icon.webp` in the theme's folder: the catalogue takes no SVG, and a PNG is several times the size.
- Do not redraw, outline or recolour the mark (the one-colour empty state aside), or set the name in another typeface beside it.

## Using it in code

The system is ported to Tailwind v4 and SolidJS, in `frontend/src/design-system/`.

- `tokens/tokens.json` is the source of the values. `tokens/*.css` sets them, one file per concern (`spacing`, `radius`, `sizes`, `layers`, `motion`, `typography`); a file in `theme/` for each palette, named by its id in `tokens.json` (`dark.css`, `light.css`), sets its colours; `theme/globals.css` exposes them all to Tailwind. Change them, and this file's tables, together: `tokens.test.ts` fails until they agree
- Colours: `bg-ground`, `bg-pane`, `bg-field`, `bg-field-soft`, `bg-well`, `bg-well-soft`, `bg-surface`, `bg-raised`, `bg-selected`, `text-foreground` (token `text`), `text-soft`, `text-muted`, `text-faint`, `border-border`, `border-border-strong`, `text-accent`, `text-brand`, `bg-accent-wash`, `text-success`, `text-method-get` and so on. Tailwind's default palette is switched off
- Type: `type-display`, `type-title`, `type-subtitle`, `type-body`, `type-body-strong`, `type-small`, `type-label`, `type-label-sm`, `type-code`, `type-code-sm`, `type-code-dense`, `type-menu`, `type-menu-code`
- Spacing: Tailwind's 4px steps match the scale (`p-4` is `--space-4`). Whole steps only, and `0.5` (2px) for a nudge; no `1.5` or `2.5`
- Size: `h-row` (26px), `h-cell` (30px), `h-bar` (34px), and the 4px steps; an arbitrary size only for a one-off listed under Layout
- Layers: `z-raised`, `z-overlay`
- Radius: `rounded-sm`, `rounded-md`, `rounded-lg`, `rounded-full`
- Focus: `focus-field` for text fields, `focus-ring` for everything else
- Everything is imported from `frontend/src/design-system`, whose `index.ts` lists it all:
  - `tokens/`: the values, the status colour map (`status.ts`) and `motion.ts`
  - `theme/`: the two themes' colours and `globals.css`
  - `primitives/`: `Text` (and `textLook`), `Separator`, `Divided`
  - `icons/`: `Icon`, `Logo`
  - `components/`, a folder each, holding `Name.tsx`, `Name.types.ts` (props and variants), `Name.styles.ts` (the maps of classes, when it has some) and `index.ts`: `ActionRow` (and `ActionList`), `Bar`, `BarButton`, `BodyPreview`, `Breadcrumb`, `Button`, `CaptionButton`, `Card`, `Checkbox`, `Code`, `CodeEditor`, `ContextMenu`, `CopyButton`, `CountChip`, `Disclosure`, `DropLine`, `DropZone`, `Dropdown`, `EmptyState`, `ErrorText`, `Floating`, `Highlight`, `Hint`, `HtmlPreview`, `IconBadge`, `Input` (and `Field`), `Kbd`, `ListRow` (the `listRow` look, and `ListRowButton`), `Loading` (and `LoadingBar`, `LoadingCover`), `MethodDropdown`, `MethodTag`, `Modal` (and `ModalActions`), `PageSection`, `Panel`, `Pill`, `ReadOnlyTable`, `RowAction`, `Screenshot`, `SearchField`, `Segmented`, `Splitter`, `Stat`, `StatusBadge`, `StatusDot`, `StatusIcon`, `StatusText`, `Switch`, `Table` (and its parts, `CellButton` and `rowMark`), `Tabs`, `TabStrip` (`stripTab`, `StripButton`), `TextButton`, `ThemeCards` (and `ThemePreview`), `Track` (and `TrackFill`, `TrackSegment`), `UrlField`, `VariableInput`, `VariableList` (and `createSuggestions`)
- **Features arrange; the design system looks.** A feature's component sets only layout: flex and grid, gaps, padding and margins, sizes, overflow, position, truncation, alignment. Colour, type, borders, radius, backgrounds, shadows and opacity come from a design-system component (`Text`, `Card`, `Bar`…) or a class it exports (`textLook`, `listRow`, `stripTab`). `src/styles.test.ts` reads every feature `.tsx` and fails on a class that sets a look. When a look is missing, add a component or a prop here, with its section below, rather than writing the classes in a feature
- HTTP methods: the `Method` enum (`lib/method.ts`, also offered by the design system), not strings; their colours are `MethodTag`'s (`methodColor`)
- Tab panels: give each the id from `panelId(name, tab.id)`
- Theme: `data-theme` on `<html>` names the palette in use, one of the ids in `tokens.json` (`"dark"` or `"light"`) or that of an installed theme, whose colours `theme/themeRule.ts` writes as a rule. A theme may leave out colours, and those are made of its others: when a token is added, say there how, or it is taken from Wayfare's palette of the same mode, and add its name to Go's list (`internal/core/themes`). The Theme setting (System, Dark or Light; dark by default) picks the dark or the light theme, System following the computer, and the `darkPalette` and `lightPalette` settings say which palette each is drawn in (Wayfare's by default)
- Text selection is off for UI chrome (labels, tabs, buttons, the sidebar). Inputs, `pre` and `code` stay selectable; add `select-text` to any other text a developer would copy.

## Tokens

### Color · Surfaces

| token | dark | light | usage |
| --- | --- | --- | --- |
| `--ground` | #131211 | #faf8f5 | Page background, the furthest-back surface. |
| `--pane` | #151412 | #fbf9f6 | The request side: selected tab, URL row and request editor; also dialogs. A tint of the sidebar's colour. |
| `--well` | #131210 | #ffffff | The response pane: darker than the request side in the dark theme, whiter in the light. |
| `--well-soft` | #131210 | #ffffff | The work area of a dialog with a sidebar: a well, but never far from the sidebar's colour, so the two meet softly. |
| `--field` | #131210 | #ffffff | Text fields, the URL field, the code editor and dropdown buttons. |
| `--field-soft` | #131210 | #ffffff | What `field` becomes on a ground lighter than the request side (the top bar, a dialog's work area), so that it looks as deep there and no deeper. |
| `--surface` | #181715 | #f3f0eb | Sidebars, toolbars, panels sitting on ground. |

### Color · Text

| token | dark | light | usage |
| --- | --- | --- | --- |
| `--text` | #c9c3bb | #47423c | Primary text and icons: a soft off-white and a warm charcoal, never pure white or black. |
| `--text-soft` | halfway from `text` to `text-muted` | same | Text a step quieter than `text` beside it, never so far as a label: the names in a URL's query. |
| `--text-muted` | #a59d93 | #6b635a | Secondary text: labels, metadata, placeholders. |
| `--text-faint` | #77706a | #857d73 | Tertiary text: timestamps, disabled copy. |

### Color · Fills and status backgrounds

| token | dark | light | usage |
| --- | --- | --- | --- |
| `--accent-wash` | #2b1c11 | #f8e8de | Accent background wash, e.g. a variable token chip. |
| `--accent-ink` | #231003 | #fffaf3 | Text or icons placed on a solid accent background. |
| `--success-wash` | `success` at 15% | same | Background behind success text: a passed check, a 2xx chip, an "On" pill. |
| `--warning-wash` | `warning` at 15% | same | Background behind warning text, such as a Secret pill. |
| `--danger-wash` | `danger` at 15% | same | Background behind danger text: a failed check, an unknown variable, a failure badge; the hover of a danger button. |
| `--danger-tint` | `danger` at 8% | same | A whole row that failed, such as a run step: quieter than a wash, as it spans the width. |
| `--row-hover` | `selected` at 60% | same | A list or table row under the pointer; `selected` once it is chosen. |

A colour is used whole or as one of these tokens, never with an opacity of its own (`bg-danger/10`): a tint not in this table is snapped to the nearest one. An element's own `opacity` takes one of three steps: 15% (the faded logo), 40% (unavailable or dimmed) and 70% (a quiet icon beside its label).

### Color · Borders and rings

| token | dark | light | usage |
| --- | --- | --- | --- |
| `--border` | #26231f | #e3ddd4 | Default hairline between regions. |
| `--border-strong` | #3d3832 | #d3cbbf | Input borders, focus-adjacent dividers. |

### Color · Palette ramps and brand

| token | dark | light | usage |
| --- | --- | --- | --- |
| `--brand` | #cc7744 | #a65526 | Wayfare's own orange, the same in every theme: the values in a URL's query. |
| `--raised` | #1c1a18 | #ffffff | Cards, menus, popovers — one step above surface. |
| `--selected` | #262523 | #ebe6de | Selected list row, active tab background, secondary button. In the dark theme a grey only slightly warm; in the light a shade of the sidebar. |
| `--selected-hover` | #32302d | #e2dcd2 | A secondary button under the pointer. |
| `--scrim` | rgb(0 0 0 / 0.55) | rgb(31 28 25 / 0.3) | Dims the app behind a modal. |
| `--accent` | #cc7744 | #a65526 | Primary action (Send), checked boxes, variables, focus rings. |
| `--success` | #7cc98f | #237a43 | 2xx status, passed checks. Always paired with a text label. |
| `--warning` | #f08a5d | #b8501c | 4xx / rate-limit status, pending checks. |
| `--danger` | #ee6f6f | #b3261e | 5xx status, failed checks, destructive actions. |
| `--info` | #7eb6f2 | #2f6fb3 | Informational accents: JSON keys, neutral callouts. |
| `--method-get` | #2ee06f | #047a2e | GET request-method tag. |
| `--method-post` | #3d9dff | #0560d6 | POST request-method tag. |
| `--method-put` | #ffb000 | #955500 | PUT request-method tag. |
| `--method-patch` | #b47aff | #7a1fe0 | PATCH request-method tag. |
| `--method-delete` | #ff4d4f | #c90a0a | DELETE request-method tag. |
| `--method-options` | #ff79c6 | #b5137f | OPTIONS request-method tag. |
| `--timing-dns` | #4fb8ab | #12796d | DNS lookup bar in the timing chart. |
| `--timing-tcp` | #e0985a | #b4641c | TCP connect bar. |
| `--timing-tls` | #b394e8 | #7650b8 | TLS handshake bar. |
| `--timing-waiting` | #6fc383 | #2e8a4e | Waiting for the first byte. |
| `--timing-download` | #6ca9ee | #2f6fb3 | Downloading the body. |

### Type

#### Styles

| style | CSS | size / line, italic, letter spacing | weight | family | usage |
| --- | --- | --- | --- | --- | --- |
| `display` | `.display`, `--text-display` | 28px / 36px | 600 | `sans` | Page and canvas titles. |
| `title` | `.title`, `--text-title` | 20px / 28px | 600 | `sans` | Section headings, dialog titles. |
| `subtitle` | `.subtitle`, `--text-subtitle` | 15px / 22px | 600 | `sans` | Card and panel headings. |
| `body` | `.body`, `--text-body` | 13px / 20px | 400 | `sans` | Default UI text. |
| `body-strong` | `.body-strong`, `--text-body-strong` | 13px / 20px | 600 | `sans` | Emphasised UI text. |
| `small` | `.small`, `--text-small` | 12px / 18px | 400 | `sans` | Secondary text, table cells. |
| `label` | `.label`, `--text-label` | 11px / 16px, letter-spacing 0.6px | 600 | `sans` | Uppercase section labels — apply text-transform: uppercase in use. |
| `label-sm` | `.label-sm`, `--text-label-sm` | 10px / 16px, letter-spacing 0.6px | 400 | `sans` | Quiet uppercase headings inside a menu, such as a context menu group. |
| `menu` | `.menu`, `--text-menu` | 12.5px / 18px | 400 | `sans` | The items of a context menu. |
| `code` | `.code`, `--text-code` | 12.5px / 20px | 400 | `mono` | Request bodies, response JSON, code snippets. |
| `code-sm` | `.code-sm`, `--text-code-sm` | 11.5px / 18px | 400 | `mono` | Inline mono text: status chips, header values. |
| `code-dense` | `.code-dense`, `--text-code-dense` | 11.5px / 16px | 400 | `mono` | A log read line by line, such as the console's rows. |
| `menu-code` | `.menu-code`, `--text-menu-code` | 11.5px / 18px | 400 | `mono` | A context menu's shortcuts. |

#### Families

| family | CSS variable | stack |
| --- | --- | --- |
| `sans` | `--font-sans` | `Inter, system-ui, sans-serif` |
| `mono` | `--font-mono` | `'JetBrains Mono', ui-monospace, SFMono-Regular, monospace` |

### Spacing

| token | value | usage |
| --- | --- | --- |
| `--space-half` | 2px | A nudge inside a dense control, such as a tab's vertical padding (`p-0.5`). |
| `--space-1` | 4px | Tightest gap: icon to its label. |
| `--space-2` | 8px | Gap between related controls. |
| `--space-3` | 12px | Inner padding of compact controls. |
| `--space-4` | 16px | Standard card and panel padding. |
| `--space-5` | 20px | Section padding. |
| `--space-6` | 24px | Gap between major regions. |
| `--space-8` | 32px | Page-level margins. |

### Radius

| token | value | usage |
| --- | --- | --- |
| `--radius-xs` | 1px | A highlighted word inside a field, such as a URL's variable. |
| `--radius-sm` | 4px | Chips, tags, checkboxes. |
| `--radius-md` | 6px | Buttons, inputs, tabs. |
| `--radius-lg` | 10px | Cards, panels, dialogs. |
| `--radius-md-inset` | `radius-md` − 1px | A corner inside a 1px border of `radius-md`, such as a joined dropdown's. |
| `--radius-lg-inset` | `radius-lg` − 1px | A corner inside a 1px border of `radius-lg`, such as a dialog's close button. |
| `--radius-full` | 999px | Pills, status dots, avatars. |

### Size

Heights from "Layout" that are not on the 4px scale. 28, 32 and 36px are `h-7`, `h-8` and `h-9`.

| token | value | class | usage |
| --- | --- | --- | --- |
| `--size-row` | 26px | `h-row` | A list row (sidebar, history, command palette), a compact field, the status bar. |
| `--size-cell` | 30px | `h-cell` | A table row, including the runner's; a menu option. |
| `--size-bar` | 34px | `h-bar` | A tab bar: the request tabs, and the section tabs above the request and response. |

### Layer

| token | value | class | usage |
| --- | --- | --- | --- |
| `--layer-raised` | 10 | `z-raised` | Above its neighbours in the flow: a sticky table heading, a dragged tab, a floating toolbar. |
| `--layer-overlay` | 50 | `z-overlay` | Menus, dropdowns and popovers, over everything but a modal (which is in the top layer). |

## Components

### Button

The action a screen wants you to take, in four weights of emphasis (`variant`), one for care, one for loss and two for a way elsewhere.

- **Primary** (`accent` background, `accent-ink` text): one per view at most — Send, Save, Call tool. Never two primaries side by side.
- **Alert** (`danger` background, `ground` text): the primary button where its action needs care. Send, and a run's Start run, Run again and Re-run failed, are `alert` when they send to a protected environment. Send then names the environment, "Send to Production", cut at 192px with the whole name in its tooltip, and keeps its width while it is Cancel. The name on Send, the environment picker's shield, and "(protected)" after the environment's name beside Start run say the same without colour.
- **Secondary** (the default: solid `selected` background, no outline): supporting actions that still matter — Cancel, Choose file, Format.
- **Outline** (`raised` background, `border-strong` outline): a quieter bordered action, where a fill would be too heavy.
- **Ghost** (no background or border): the least important action, usually Cancel, or a toolbar icon button.
- **Danger** (`raised` background, `danger` text, a `border-strong` outline that turns `danger` on hover, over `danger-wash`): an action that loses something, such as Delete. The label says what it does; never rely on the colour.
- **Link** (underlined `accent` text, in the type and line height of the line it is in, with no size of its own): leads to where something is changed, such as "Change in settings", or to a page in the browser, named in two words, such as "Theme guide".
- **Quiet link** (`quietLink`: the same in `text-muted`): a link for something seldom needed, which should not draw the eye, such as "From file" over the extensions.
- **External** (`external`, on any variant): the `ArrowOut` icon, 14px, after the label of a button that opens the browser. Every such button has it.
- **Hover:** primary and alert brighten by 10%; secondary turns `selected-hover`; outline turns `selected`; ghost turns `selected` with `text`; link brightens; quiet link turns `text`; danger takes a 10% `danger` tint and a stronger outline. A disabled button does not change.
- **Disabled:** 40% opacity, `cursor: not-allowed`. Never gray out text to below 40% — it should still be readable as a label, not vanish.
- **Sizes:** `md` 36px, `sm` 28px, `xs` 24px with 8px across. `xs` is for a ghost action in a thin row, such as Test history and Export beside a runner's breadcrumb, divided by a 1px `border-strong` line 14px high.

36px high; the small size, for a pane's toolbar, is 28px; icon buttons are 28px square, or 24px (`tool`) in a floating tool group. Label in `body` (13px/400), or `small` (12px/400) on a ghost button, with an optional 14px icon before it (Send). A button with only an icon needs an `aria-label`. `regular` sets the label in `small` instead, for a button among regular-weight controls, such as Format beside the body types.

### CopyButton

A button that copies something: an agent's setup, a key, a command. It is an `sm` `outline` Button (`primary` where copying is what the page is for) with the `Copy` icon before its word, and for two seconds after it copied it shows a check and "Copied". `iconOnly` leaves the icon alone, 28px square with its `label` as a tooltip, in a row with several actions, such as a key's.

### ActionRow

A thing and what can be done with it: a setting, a server that agents may send to, a change to undo, a key. Every such row in the app is one of these.

- The title in `body`, under it one line or a sentence or two in `small` `text-muted`, and before them a 16px icon or a StatusDot (`lead`), if any, 12px away. It is at least 36px high.
- The actions stand at the right, 8px apart, centred on the row: `sm` `outline` Buttons (`icon` for one whose icon says enough, such as the eye that shows a key), or one control, such as a Switch or a Dropdown. A field among them is `short`.
- `ActionList` is a list of them: a Card whose rows have 12px at each side and 8px above and below, with a hairline between them. Settings, which are groups of their own, stand without the box.

### Breadcrumb

Where something is kept, as a trail above it: collection › folder › request, or collection › folder › Run in a runner tab.

- A 20px row of `small` text in `text-faint`, with a 12px caret `Icon` between steps. The last step is the current one: `text-foreground`, marked `aria-current="page"`.
- Places are at most 160px wide and the last step takes what is left, so a long name is cut short before the places are.
- A `note` says something of the last step. It is a group of its own, so that it does not read as part of the name: 12px after it, a 1px `border-strong` line 14px high, 12px more, a 12px clock, and the text in the same `text-faint`. It ends with the part that counts, semibold in `text-muted`: "Last modified · **Just now**", or "Last modified by" and the name of an agent. It is cut short before any name is, and its tooltip holds it whole.
- Give it `steps`; where it sits (padding, its ground) comes from `class`. The request tabs and the runner tab both use it.

### Checkbox

A native `<input type="checkbox">` drawn at 14px with `radius-sm`.

- **Checked:** `accent` background with an `accent-ink` tick.
- **Unchecked:** no fill, a `text-faint` outline that turns `text-muted` on hover.
- Always has a label or `aria-label`.

### Switch

An on/off setting that takes effect at once, such as Follow redirects. For choosing items in a list, use Checkbox. A native `<input type="checkbox" role="switch">` drawn as a 36×20px pill with a 12px round thumb, 4px in from its edge.

- **On:** `accent` track, `accent-ink` thumb on the right.
- **Off:** no fill, a `text-faint` outline that turns `text-muted` on hover, `text-muted` thumb on the left.
- The thumb slides, except with reduced motion.
- Always has a label or `aria-label`.

### Input

A single-line text field: params, headers, tool arguments, run settings.

- **Label** above the field, `small` style (12px), `text-muted` — never inside the field as the only cue (placeholders disappear once a value is typed).
- **Default:** `border-strong` outline, `field` background so it reads against its pane.
- **Focus:** a muted outline (`accent` mixed 45% into `border-strong`) plus a faint 2px `accent-wash` glow (`focus-field`). Buttons and other controls use the full ring: `accent` outline plus 3px `accent-wash` (`focus-ring`). Never remove `outline` without replacing it.
- **Error:** `danger` outline with a short message below in `danger`, `small` style (`ErrorText`). Pair the color with the message; never rely on the red border alone.
- Values that are data (URLs, keys, numbers) render in `font-mono`; the label stays in `font-sans`.
- `short` makes it 28px high, not 36px, to stand beside an `sm` button in an ActionRow.
- A control that belongs to a field, such as the method beside the URL, shares its box: one border, a divider between them, and the box shows the field focus (`focus-field-group`).
- `cell` is a field inside a closed table's cell (Params, variables): 26px, no edge or ground of its own, as the table draws them. `plain` holds words rather than code, such as a description, in `body` and `text-muted`.
- `seeThrough` draws only the caret and the selection, over a copy of the text that lies under the field, as in a VariableInput: a copy over it would hide them. The selection is `accent` at 30%, as in the CodeEditor. The class for it, `see-through`, is the UrlField's too.
- `search` is the top bar's search field: 26px, on `field-soft`, as the environment dropdown beside it is, with a `border` edge, in `small` and `text-muted`; its right padding leaves room for the shortcut at its end, and `iconRoom` leaves room at its start for a 14px icon, such as the top bar's magnifier.

### Field

A label above its control, for a form in a dialog: a name, a folder, a variable.

- What is typed or picked is `text-foreground`, brighter than its label; a placeholder is `text-faint`.
- The label is `small`, `text-muted`, 8px above the control, and wraps it in a `<label>`, so a click on the words focuses the field.
- One control per Field. Its error goes under the whole form, in `ErrorText`.

### ErrorText

What went wrong, as a sentence where the user acted: under a form, a field or a list.

- `small`, in `danger`, broken anywhere so a long path or message never widens its box; selectable, so it can be copied.
- `role="alert"`, so a screen reader says it as it appears.
- Spacing comes from `class`. Where there is no form to put it under, use a notice instead (`failed` in `dialogs.ts`).

### Hint

A note that explains what is around it: under a field, or above a form.

- `small`, `text-muted`, with a 14px info mark before it in `info`, beside its first line. The mark sets it apart from a field's label and value.
- For what is good to know. What went wrong is `ErrorText`.
- Spacing comes from `class`.

### EmptyState

What a list or table says when it has nothing to show, in `text-muted`: what will fill it, or what to do ("No runs yet. A run is kept here when it ends.").

- Spacing and alignment come from `class` (`px-2` in a sidebar list, `py-6 text-center` in a table's place).
- Not for a wait (`Loading`) or a failure (`ErrorText`).

### Loading

A view waiting on Go, where its list or table will be: a 14px spinning `Spinner` and what is loading ("Loading history…"), in `small` and `text-faint`.

- `role="status"`, so a screen reader says it. The spinner stands still when motion is reduced.
- Shown only on a first load, or when the view moves to other data (another collection); a refresh keeps what is on screen.
- Spacing comes from `class`.
- `LoadingBar` is the wait for a send: a 2px line along the top of the response pane, a third of its width in `accent` sliding across, shown only after a moment so a quick answer does not flash it. Hidden from screen readers, as the pane's words say the same; gone with reduced motion.
- `LoadingCover` covers a preview until it has loaded: a spinner and "Loading preview…" in `text-faint`, centred on `well`. It goes in a `relative` pane.

### CodeEditor

A multi-line editor for code, such as a request body, and the viewer for a response body. Built on CodeMirror 6.

- Looks like an Input: `field` background, `border-strong` outline, `radius-md`, the muted field focus. Text in `code`, or `code-sm` with `dense`, for a box in a dense log such as the console's. Under attached `Tabs` (`quietFocus`), the focus is the border at full strength instead.
- Line numbers in `text-faint`; the current line is lightly `selected`.
- Read-only, a new text replaces the old and goes back to the top, unless it only adds to the end, as the rest of a big body does when it is read: then it is added, and the place being read stays.
- JSON colours match the response: keys `info`, strings `success`, numbers `warning`, `true`/`false`/`null` `method-patch`.
- With `variables` (the request body), each `{{name}}` is a chip as in the UrlField, and typing `{{` suggests names as a VariableList does: up to three `option` rows on `raised`, the rest of the chosen name in `text-faint` at the caret, Tab or Enter to take it.
- JavaScript (the test script) uses the same colours; keywords are `method-patch` too, and comments `text-faint`.
- Indented HTML and XML: tags `info`, attribute names `warning`, their values `success`, comments and doctype `text-faint`.
- A mistake is underlined, and said in words beside the editor, never by the underline alone. The script editor finds syntax errors with the parser (`checkJavaScript`), so it says where the code stopped making sense (for example "Line 3: unexpected =>"), not always why.
- Tab indents; Escape then Tab moves to the next control.
- A floating tool group (`raised` background, `border-strong` outline, `radius-md`, ghost 24px `tool` buttons, with a 1px `border-strong` divider between them that stops 4px short of the group's top and bottom) can sit over the editor's bottom-right corner, 16px in from the right to clear the scrollbar, as the Scripts tab's guide and Format buttons do.
- `wrap` makes an edited editor wrap long lines as a read-only one does, so that only the vertical scroll is left. `controls` gives `format`, which re-indents the text by the language's rules (indentation only; it does not move text between lines).
- Objects and arrays fold from the arrows beside the line numbers, or with the keyboard.
- Read-only (a response): uncoloured text is `text-muted`; no box, current-line tint, cursor or focus outline; text can still be selected and copied. Long lines wrap, and Tab moves on. A line over 10,000 characters, as in a minified body, is drawn as rows of 10,000, so its line numbers count rows; copying gives the text as it was given, without them.
- A response body has a 32px bar above it, its buttons and Pretty/Raw control 24px high: a chevron that hides or shows the timing chart (only while the chart is on in Settings), the title "Body data" in uppercase `label` and the media type in `code-sm`, `text-faint`, on the left; Pretty/Raw (always there; a body with no better layout looks the same in both), plus Preview for HTML, which draws the page on a light ground (a picture or PDF offers Preview and Hex; other data Hex and Raw, Hex being a dump of 16 bytes a line: offset, bytes, and them as text), for JSON a filter button, full screen, and a menu button (three lines) whose menu (`toggleContextMenu`) holds Find in body (with its shortcut), Copy body (Copy shown body when only part is read) and Save body… on the right.
- Find (from that menu, or ⌘/Ctrl F with the focus in the body) opens a `Floating badge` in the body's top right corner, 384px wide, 4px from the top and 16px from the right: the field (the top bar's `search` look), "3 of 12" in `small`, `text-faint`, then previous, next and close as ghost icon buttons. Every hit is marked in the body in `warning` at 22%, the current one at 45% with a `warning` outline (the editor's `mark` control), and the current one is scrolled to the middle (`reveal`). Enter goes to the next, Shift+Enter the one before, Escape closes it. When only part of the body is searched, a line under the field says so, in `small`, `text-faint`.
- The full-screen view is the same body and bar over the whole window, with its own find box. Its bar starts with the media type and size in `code-sm` (with "only the start is shown" in `warning` when it is), has Collapse all and Expand all for JSON, and no full screen button.
- Filter opens a bar under the body, ruled off at its top: a JSONPath field, Clear filter while one is applied, and close. Its result is shown in place of the body; an error is an `ErrorText` under the field.

### Code

JavaScript that is only read, such as the examples and snippets in the test-script guide.

- Coloured as in CodeEditor: property names `info`, strings `success`, numbers `warning`, keywords and `true`/`false`/`null` `method-patch`, comments `text-faint`; everything else `text`.
- Inline (`code` type, in a line of text) or `block`: a box with a `field` background, `border` outline, `radius-md` and 12px padding, scrolling sideways if a line is long.
- Drawn as text nodes, never as HTML. The text can be selected and copied. Use it, not a bare `<code>` or `<pre>`, wherever the guide shows code.

### CountChip

A count in a small pill: the request's Params and Headers, the response's Headers, Cookies and Tests in their tabs, and the tests of a send in the console.

- `radius-full`, 4px across, `code-sm`. One that reports no result is filled with `border-strong` at 60%, which shows on a selected tab too.
- A `status` tints it by how the tests went (`lib/tests.ts`): `success` on `success-wash` when all passed, `warning` on `warning-wash` when some failed, `danger` on `danger-wash` when none passed or a script could not run to its end. It then says so in words, as a tooltip and read out, so the colour is never alone. A run's Tests columns, in its log and results, colour their count in `StatusText` by the same rule.

### Context menu

The app's own right-click menu, replacing the webview's.

- Looks like a Dropdown's list: `raised`, `border-strong`, `radius-md`, 4px inside; at least 200px wide.
- Items are 29px high, `radius-sm`, in `menu`, highlighted with `selected` under the mouse or keys. Shortcuts sit on the right in `menu-code`, `text-faint`, with the platform's modifier.
- Unavailable items stay in place, at 40% opacity. Group with a thin separator; a group may have a heading in `label-sm` (uppercase, 10px, regular weight), `text-muted`, which lets its items drop the repeated noun.
- Each item has a soft icon before its label: a 14px `Icon` in the item's colour at 70% opacity, from `MenuIcon` in `menus.ts`. If any item has one, an item without keeps the space, so labels line up.
- An action that destroys something is written in `danger`, its icon too, and comes last in its group.
- A row that has a menu may also offer it from a ⋯ button (20px, `text-faint`), shown under the pointer or the focus, opening the same items under the button. Sidebar folders have one.
- Over a modal dialog it is drawn inside the dialog, as the page behind is out of reach.
- Opens at the pointer and stays inside the window. Arrows, Home, End and letters move; Enter picks; Escape, Tab, scrolling or a click elsewhere close it.
- A button that opens a menu (`toggleContextMenu`: a ⋯, Preferences, Export) closes it when pressed again.
- Offer only actions that work.

### Dropdown

Pick one of a short list: environment, HTTP method, auth type, reason code. It replaces the native `<select>`, so the menu matches the app.

- Same radius as Input, with a `border` edge, in four heights (24, 26, 28, 36px); 24px (`2xs`) sits beside 24px buttons, as the raw body's format does above its editor; 26px, in `type-small`, is for the top bar.
- `icon` puts a 14px `Icon` in `text-muted` before the value, for a choice whose value alone does not say what it is, and makes the label its tooltip. The top bar's environment picker shows the sheets of the sidebar's Environments row, or `Ban`, a circle with a slash, while no environment is in use. While a protected one is, the tooltip says "Protected environment".
- `disabled`, at 40%, shows a choice that cannot be changed for now.
- `ghost` has no border or fill, only a `selected` ground under the pointer and while open. The sidebar's collection switcher is one, filling the row beside its actions button.
- Menu: `raised` background, `border-strong` outline, 30px options with a 4px gap between them; the chosen one shows a tick.
- An option may have a soft 14px icon before its value, `text-muted`, shown in the list and on the button once picked, as the auth types do. The value stays written out.
- An option to be careful with (`alert`) has a 14px icon in `danger` after its value, in the list, before the tick, and on the button, with a label for screen readers: a protected environment has `ShieldCheck`.
- An option can be the choice of nothing (`none`), as the top bar's "No environment" is: it is in `text-muted`, in the list and on the button, so an environment in use stands out in `text`, and it comes last, a `border` line over it setting it apart from the real ones.
- `action` adds a button at the foot of the menu, under a `border` line, with a 14px icon in `text-muted`: the top bar's environment picker has Manage, with Settings' cog, which opens the Environments dialog. The arrows reach it after the last option.
- Keyboard is required: Enter, Space or arrows open; arrows, Home, End and letters move; Enter picks; Escape and Tab close.
- `MethodDropdown` colours the button and each option with its `method-*` token.

### MethodDropdown

The HTTP method picker: a `Dropdown` of the `Method` enum.

- The button and each option are in `code`, semibold, in their `method-*` colour; a method without one is `text-muted`.
- `joined` drops its own edge so it sits in the URL field's box, sharing the field's focus; alone it takes a `raised` ground.

### Variables

A `{{name}}` in the URL is `accent` on `accent-wash`. One with no value in the environment in use is `danger` on a `danger` tint with a wavy underline, and the field's tooltip names it.

### Binary body

The Body's Binary type is a box that fills the panel: a `border` edge, `radius-md`, its content centred. Empty, it shows a 20px `FileUp` icon in `text-muted`, "Choose a file to send as the body." and an `xs` Choose file… button. With a file, a 20px `File` icon, the name in `code` `text`, the full path under it in `code-sm` `text-faint` (both cut short with an ellipsis, the path whole in its tooltip), then Replace… and a ghost Remove.

### Sidebar

Boxed `Tabs` at the top, 34px like the request tabs beside them, pick between the collection's saved requests and its history. History rows are like saved-request rows: method, path in `type-code-sm`, then the status as a number (or "Failed") in its status colour, under a day heading that folds it away, with the same arrow as a folder. Above them, a `row` with the clock icon, Test history, opens the kept runs of the collection.

### Command palette

The top bar's search field, 26px high with a `border` edge and `type-small` text in `text-muted`, its shortcut in a `border` edge too (Esc while the list is open), opens a box around itself, on ⌘/Ctrl K, a click or typing: 470px wide, at most 460px high or 75% of the window's height, `raised` with a `border-strong` edge. The field is at its top, 4px in on every side, as the rows are, then a hairline from edge to edge, then the list. The field is 400px wide; as the box opens it grows to both sides, to 460px, and drops 4px. Commands are 30px rows under `type-label` group names, a method tag first on a request, a 14px icon in `text-muted` at 70% on any other row, and a folder or shortcut last. Along the foot, under a hairline from edge to edge, are the keys: ↑↓ Move, ↵ Open, Esc Close, / Commands; the list scrolls, the foot stays. The highlighted one is `selected`. The focus stays in the field until Escape, which closes the search: the list goes, the field is emptied and the sidebar shows everything again. What is typed also filters the sidebar, unless nothing there matches it. With nothing typed, the list has up to five other open tabs, then the commands, so that Enter pressed at once never changes the environment. Typing looks in the saved requests and the commands: every word must match, a name that starts with what was typed comes first, and the group with the closest match leads (`lib/search.ts`). At most five requests are listed, then a row that shows them all. Groups are Requests, Tabs (the open ones), Switch, Actions and Settings; `/` offers their names, and `/settings tls` looks only there. Open tabs are searched only that way (`/tabs`).

### Modal

A short task over the app that doesn't need the screen behind it, such as Settings.

- Centred, 460px wide, `pane` background (a tint of the sidebar's colour), `radius-lg`, over a `scrim`.
- The `lg` size is 760px wide with its content edge to edge, for a dialog with a sidebar, such as Settings: 160px of vertical tabs (Appearance and Requests at the top, Extensions, Shortcuts and About at the foot), then a scrolling panel, 480px high so that it does not jump between tabs. Each tab has its section's 14px icon before its label, and so has each group's heading in Shortcuts. Settings starts at Appearance each time it opens, and Extensions at its list, unless it is opened at one setting or at Shortcuts. Environments starts at the environment in use, unless it is opened at a set of variables that scripts keep.
- Extensions in Settings is a list, then a page for the one opened, in the same panel. Over the list are its title, "Browse extensions", in `subtitle`, with a `quietLink` button at the right, "From file", after its icon (`FileUp`); a `search` field with an `sm` `outline` button, "Search", which goes to the field, as the list follows the typing; then a `Segmented` that keeps Tools, Themes or Installed, starting at Tools (at Themes from More themes in Appearance); under them, Installed and Available, each with a `label` heading. A row is a `ListRow` `item`: an `IconBadge` with the extension's own icon, or the icon of its type, the name, over one line in `small` (its description, or "Dark theme · Publisher" for a theme that has none). Under Installed, where the two kinds are mixed, the name is followed by "· Tool" or "· Theme" in `text-muted`; tools always come before themes. One that is part of the app has an `outline` `Pill` after its name, "Built-in". At the right are a `Pill` when there is something to say (In use, Installed, Update available, Needs Wayfare 1.3.0, Cannot be used), and a chevron. The page starts with a ghost button back to the list, then a header: a `lg` badge, the name in `subtitle` with the pill beside it, one line on what it is, and its buttons at the right, the next step the `primary` one (Install, Update, Use theme). Uninstall asks in the same place. Under it is what the extension is, for a theme a `ThemePreview` beside its description and any `Screenshot`, then Information (a `dl`), with a `label` heading and ruled off by a hairline. The focus goes to the back button on opening, and to the row on going back. The page for a theme from a file has a `link` button beside its title, "Theme guide". "Install extensions" in the command palette opens the list with the focus in the search.
- About in Settings is the logo (`Logo large`) over one line on what the app is, and a `dl`: version, with a `link` button What's new beside it, platform and license. Then two `PageSection`s. Updates is an `ActionList`: how an update is (in `success` with a check when up to date, a spinner while it checks, or an error) with a button that checks; the update channel, Stable or Beta, in an `sm` Dropdown (disabled while a version downloads or waits for a restart); and the switch for checking automatically. A new version takes the place of the first row, as a `Spotlight` over the list: "Wayfare 1.2.0 is here" over the title of its release notes, or a bar and the percentage while it downloads, or why that failed, with What's new and an `sm` button for the next step (`primary` to update or restart, `outline` to cancel or open the Releases page). Why the app cannot update itself, and the command to copy, stand under it. Links (Website, Release notes, Privacy policy, Source code, Report a problem) are `ListRow` `item`s in two columns, each with an arrow at its right, which open in the browser.
- What's new is an `lg` Modal: a `Spotlight` `band` with the title of the release notes over the version, its day and the version in use (for the notes of the version in use, only that it is the one you have); then what is new, a list with an `accent` dot before each thing, which scrolls; and at the foot Full notes (`external`), Later, and the same next step as in About, or Close alone when there is none. It opens only when asked for.
- In a dialog with a sidebar (`sidebar`: Settings, Environments), the header and the sidebar are on `surface` and the work area on `well-soft`, so it reads apart from its frame. Where a palette's `surface` is much lighter than its `well`, as in the PyCharm Dark and Apple Music Dark themes, `well-soft` lies between the two; elsewhere it is the same as `well`.
- The `xl` size is 1040px wide (less in a narrow window), content edge to edge, for a table whose names need the room, such as Test history.
- The `full` size fills the window but for a 32px margin, for reading something large, such as a response body. Its content runs edge to edge.
- A 36px header with the title in `body-strong` and a close button that fills its right corner, 40px wide; Escape and a click on the scrim also close it.
- A bigger dialog that is a place of its own puts a 16px `icon` in `text-muted` before its title, the one that opens it elsewhere: Settings' cog, the Environments sheets, the Writing scripts book, and the icons of the menu items that open Auth (the lock), Import, Export, New collection and New folder. Short questions, such as naming a request, have none.
- Built on `<dialog>`, so focus stays inside and returns to the opener. It opens with the focus on its title, so no control looks chosen; Tab moves to the first one. A dialog that asks for typing starts in that field instead (`data-autofocus`), with its text selected.
- `shownModal()` gives the modal on screen, or null. Window-wide shortcuts and the command palette wait while one is open, and a context menu opened inside one is drawn in it.
- Changes apply as they are made, so there is no Save button.
- A dialog that asks a question ends with its buttons in a row at the right, 8px apart (`ModalActions`), the one it wants last.

### MethodTag

A request's HTTP method, shown as colored mono text — in the sidebar, request tabs, the URL bar and history.

- `font-mono`, `code-sm` size (11.5px), weight 600, no background or border — it's a label, not a button.
- Color comes from the matching `method-*` token. The six colors are fixed and never reassigned, so a method is recognizable by color alone across the whole app — but always keep the word visible too; never color alone.
- Do not invent a new color for another method (QUERY, HEAD, and any added later): reuse `text-muted` with the word itself carrying the meaning.
- `width` lines methods up in a column: `sm` (40px) in a list row, `md` (52px) in a runner table. A longer word, such as OPTIONS, widens it in its own row, so the space before the name stays. Without it the tag is as wide as its word, as in a request tab.
- `dense` sets it in `code-dense`, on a 16px line, for a row of a dense log such as the console's.

### Tables

Every table is a `Table` in one of three designs, with `TableHeading`, `TableRow`, `TableCell` and `TableRowHeading` (the cell that names its row, such as a request in a run) inside it. Each part takes its look from the table's `variant`; a column's width goes on its heading's `class`. A table that draws only its rows in view gives `rowCount`, and each row its `aria-rowindex`, so a screen reader still counts them all. Headings are `label` in `text-muted`, written in sentence case ("Value"), as `label` sets the capitals.

| variant | for | looks |
| --- | --- | --- |
| `closed` | tables that are edited: Params, Headers, the Body form, Environments | a `border` line round it with `radius-md` corners; a 28px heading row tinted `surface`; 30px rows with a `border` line between them, none between columns. A cell holds its field edge to edge (`focus-field`, no box of its own) |
| `striped` | short lists that are only read: a response's headers and cookies (`ReadOnlyTable`) | a 28px heading row with a hairline under it; no lines between rows; every second row on `surface`, with `radius-sm` corners |
| `lined` | long lists that are only read: a run's steps, Test history, the Writing scripts guide | a 32px heading row, which `sticky` keeps in view as the table scrolls; a `border` line under every row but the last; 30px rows (`h-cell`), taller only where a cell wraps |

- A table whose lines or tints are on its cells (`striped`, `lined`) keeps them apart (`border-separate`): a row cannot be rounded, and a sticky heading keeps its line only on its cells.
- A row of a run's steps says how it went by its ground (`TableRow`'s `mark`): `failed` on `danger-tint`, `sending` on `accent-wash`. A row outside a table takes the same ground from `rowMark`, as the console's failed sends do. A row a click picks (`pickable`) washes `row-hover` under the pointer; the one `picked` is `selected`, with a 2px `accent` edge inside its first cell, over any mark.
- A cell's type and colour come from its `variant` and `tone` (as on `Text`), such as `code-sm` in `text-faint` for a step's number; its alignment and truncation from `class`.
- `CellButton` fills a closed table's cell and reads like its text, in `code`, 26px high, washing `selected` under the pointer: the name of a file to send, which a click changes.
- `ReadOnlyTable` draws a name and a value, the names in 30% of the width, with an optional `text-faint` line under the value, and an optional remove button ending each row. Its text is `text-muted`, in `code`, and can be selected. A row with a `status` starts its value with a 14px check (`success`) or cross (`danger`) icon, as for a test result; the value still says "Passed" or "Failed" in words.

The response's Tests tab is not a table. Each script that ran is a section ("Before request", "After response"), divided by `border` lines that run edge to edge. Its header is a button that folds the section (a 12px chevron, `text-faint`, then the title in `body-strong`), and ends with a `StatusBadge` summary (`success` when all passed, `warning` when some failed, `danger` when none passed, such as "5 passed, 1 failed") and the run time in `code-sm` `text-faint`. Under it, indented 24px, each test is a `StatusIcon` and its name in `body`; a failure adds its reason below in `code` `danger`.

### RowAction

A small icon button that acts on its row: remove a header or a variable, close a tab, open a folder's menu.

- 20px square, `radius-sm`, a 14px icon in `text-faint`; under the pointer, `text` on `selected`.
- `reveal="hover"` (the default) hides it until its row, the nearest `group`, is under the pointer or has the focus, or the button itself has it, so a list stays calm. `reveal="always"` keeps it there, as on the selected tab.
- Its `label` is said by a screen reader and is its tooltip, unless a `title` says more ("Close (⌘ W)").

### Screenshot

A picture of an extension at work, on its page: as wide as its place, with a `border` edge and `radius-md`. One that cannot be loaded is left out.

### SearchField

The field over a list that narrows it as you type: an Input with the `search` look and a 14px magnifier at its start. Its `label` ("Search shortcuts") is its placeholder and its name for a screen reader. Extensions and Shortcuts in Settings have one at the top.

- Shortcuts are found by what they do, their group and their keys, by name too ("cmd", "escape"). The groups keep their places, those with no match go, and with none left an EmptyState says so.

### Segmented

Pick one of a few choices that should all stay in view, such as the body type.

- A row of 28px items in `small`, with no box around the group. The chosen one has a `selected` background, a `border-strong` outline and `text` color; the others are `text-muted`.
- Native radio buttons, so arrow keys move between them. Focus shows as an `accent` outline.
- Wraps onto a second line in a narrow pane.
- **Grouped** (Pretty/Raw): one 28px box with a `border-strong` outline around two or three short choices; the chosen one is filled with `selected`, with `radius-sm`.
- **Solid** (the body type): 24px items; the chosen one looks like a secondary button (`selected` background, in the regular weight like the rest); the others stay plain, turning `selected` under the pointer.
- Disabled: 40% opacity.
- For switching between a pane's sections use Tabs; for a longer list use Dropdown.

### Stat

A figure with its name: the counters of a run while it goes, and the cards of its results.

- The name in `label` (11px uppercase, `faint`) above the value in `subtitle` (15px/600). A time or a size is `mono` (JetBrains Mono, 500).
- `unit` follows the value in `small`, `muted`: "13 / 15 passed" is the value 13 and the unit "/ 15 passed". `note` is a `small`, `faint` line under it.
- The value takes a status colour only when it says so in words too (a failed count beside the word Failed).

### StatusBadge

A result's state — an HTTP response, a test, a rate-limit check, an MCP server's connection.

- A small dot (`radius-full`, 8px) in the status color, plus a text label in the same color, `body-strong` (13px/600). The dot and the label are never shown without each other.
- `success` / `warning` / `danger` map to 2xx / 4xx-and-rate-limited / 5xx-or-failed. `info` is for neutral state (protocol version, connection info), shown as a pill on `selected` background when it needs to stand out in a crowded header.
- Keep the label specific ("200 OK", "429 Too Many Requests") rather than generic ("Success", "Error") wherever the real text is known — it's one of the first things a developer scans for.

### StatusDot

A small round indicator, used by StatusBadge, the sidebar's live tool, and "Unsaved changes".

- 6px (`sm`, the default) or 8px (`md`, inside a StatusBadge), `radius-full`, in a status colour (`success`, `warning`, `danger`, `info`, or a plain `muted` for "unsaved"), or `accent` for something going on that is not a result, such as a run's Running. `dim` fades it to 40%.
- `glow` adds a 6px soft halo of the same colour. Off by default: use it only where something needs attention at once, such as a failure that must not be missed. A green or neutral dot never glows.
- Colour alone says nothing: give it a `label` (announced as an image, and shown as a tooltip) unless text beside it says the same; without one it is hidden from screen readers.
- Do not draw a dot by hand with `rounded-full`; use the component.

### StatusIcon

A green check or a red cross for a result that passed or failed, as on a test row.

- 14px, Bold weight, `currentColor` in `success` (check) or `danger` (cross).
- Shape and colour say it twice, but it is still never alone: a row says "Passed" or "Failed" beside it. Without a label it is hidden from screen readers.
- `warning` is an amber triangle, for a check that did not fail but needs a look, such as a variable read before anything sets it.
- Use it, not a hand-drawn check or cross, for a pass or a fail. A neutral state (unsaved, live) stays a StatusDot.

### StatusText

A result in words after its StatusIcon, both in `success`, `warning` or `danger`: "3 passed", "2/3", "1 of 4 failed".

- 4px between icon and words; the type comes from where it sits, or is `small` with `small` (as in Test history).
- The variants (`StatusVariant`, `ResultVariant`) and their text colours are defined once, in `design-system/tokens/status.ts`; every Status component and any code that picks a status colour reads them from there.
- Use it wherever a count or a word says how tests or a run went, so the icon is never alone and the colours never differ.

### PageSection

A part of a page, such as an extension's in Settings or a tab of the MCP server's dialog: a `border` hairline over it, then its heading in `label`, `text-muted`, and what it holds, 8px apart. An `action`, such as a `link` button to a guide, stands at the right of the heading.

### Panel

A card with a header, stacked with others in a column: a run's Requests and Before you run, its results and Failed tests, Now sending and Failures.

- `surface`, `border`, `radius-md` (tighter than other cards, as a runner screen packs several), with 8px between panels. The header is at least 40px, 16px across, with a hairline under it; the title is `subtitle` or, for a smaller side panel, `label`. What else the header shows (a count, a filter, a button) follows the title.
- `foldable` makes the title a button with a 12px chevron that folds the panel to its header. Give it only when the column holds more than one panel: a lone panel has nothing to give its room to.
- Panels share the column's height: `fill` takes what is left, `part` what it needs up to 40%, `auto` only what it needs. A folded panel takes its header only, and when the main one folds, the one under it takes `fill`.
- A list inside scrolls itself, so the column fills the window without the page scrolling. Table headings stay pinned at the top.

### Pill

A small rounded label beside a name: "Active" on the environment in use, "sets post_id" and "reads post_id" on a request to run, and who sent a request in the console.

- `radius-full`, 8px across, `small` (12px), or `code-sm` with `mono` for a name a developer would copy, such as a variable. `dense` sets it in `code-dense`, 6px across and with no edge, so 16px high, for a row of a dense log such as the console's.
- `success` (green on a 15% green wash) for a state that is on, such as Active; `accent` (`accent` on `accent-wash`) for what needs the eye; `muted` (`muted` on `selected`) for plain facts; `outline` (a `border-strong` edge, no fill) for the lesser of a pair.
- Inside, a quiet word may lead in `faint` with the name after it in `foreground`: `sets` **post_id**. A run's variables use `muted` for sets and `outline` for reads, never a colour, so a row of them stays calm beside the checkboxes and method tags.
- A row shows at most three; the rest go in one `+N` pill whose tooltip names them.
- Always words; it is never coloured alone. Not for a result: that is a StatusBadge.

### Splitter

A draggable divider between two regions. Vertical (the default) between two side by side, such as sidebar and work area, or request and response: it sets the width of the region before it. Horizontal (`orientation="horizontal"`) above a panel at the bottom, such as the console: it sets the height of the panel after it, which grows as the divider is dragged up.

- No size of its own: an 8px grab area sits over the hairline its panes already draw, with a `col-resize` cursor (`row-resize` when horizontal). The panel under a horizontal one draws it as its top edge, as the console does, so it comes and goes with the panel. A 2px line shows on hover (`border-strong`) and while dragging (`accent`).
- A `role="separator"` left out of the Tab order, so that Tab goes from field to field. A double-click restores the default; if given the focus (by a screen reader), the arrow keys along its axis move it 16px (Left and Right, or Up and Down, Up making the panel taller), Home and End jump to the limits and Enter restores.
- Always set limits, so neither side can be squeezed away.

### Drop zone

`DropZone` takes one file dropped from outside the app: a dashed `border-strong` box with `radius-md`, its content centred. While a file is over it, the border turns `accent` and the box `selected`. Dropping needs a pointer, so it always holds a button that does the same.

### Tabs

Mutually-exclusive views, in a row, or in a column (`vertical`) down the side of a dialog. Four looks:

- **Section tabs** (Params, Headers…, the response's and Settings'; 24px in a row, 28px in a column): in a row the label is `small` with 6px each side, to keep them compact; the active one has a `selected` background with `radius-md` and `text` color; the others are `text-muted` with no background.
- **Boxed tabs** (`boxed`, the sidebar's): 34px boxes sharing the width, divided by `border`. The active one has the sidebar's `surface` background, so it joins the list below, and `text` color; the others have a `pane` background and `text-muted`. Each has a 14px icon at 70% before its label.
- **Attached tabs** (`attached`, the Scripts tab's Before request and After response): folder tabs on the top edge of the editor they switch, 8px in from its corner, 24px high with `radius-md` on the top corners. The selected one takes the editor's `field` ground and a `border` outline, open at the bottom, so tab and editor read as one shape; the others are `text-muted` with no background, turning `text` under the pointer. The editor under them shows its focus by its border at full `border-strong`, and the selected tab's with it, not by the accent outline, which would leave the tab out (`CodeEditor`'s `quietFocus`).
- **List of tabs:** while the tabs do not all fit, a `StripButton` before Save says how many are open ("11 tabs", with a caret) and opens a `Floating` list of them under it, 320px wide, at the one shown: a filter field, which finds a tab by its name, method or URL, over rows of 30px with the method, the name, the dot of unsaved work and a close button (`RowAction`), which shows on the highlighted row and on one under the pointer. The list stays open as tabs are closed, but for a tab with unsaved work, where the question takes its place, and goes once the tabs fit. The focus stays in the field; the arrows and Enter pick, Escape closes.
- **Open request tabs:** when there are more than fit, the strip scrolls sideways, and by itself to keep the active one in view. The active one has a `pane` background (so it joins the URL row below, apart from the `surface` tab bar), `text` color and a 2px top border in the request's `method-*` color at 60%, as the full color glares at that width (a runner's, `accent`). The others are `text-muted` with a transparent border, so text doesn't shift on selection. Each has a close button, a 14px cross in a 20px square that turns `selected` under the pointer; it shows on the active tab, and on others while hovered or focused. A tab with unsaved work (a changed saved request, or a new one typed into) has a 6px `text-muted` dot after its name. While the selected tab has one, the status bar shows the same dot with "Unsaved changes". Saving shows a `success` tick and "Saved" there for two seconds. Tabs are put in order by dragging one, which then follows the pointer above the others, raised on `raised` with a `border` line all round, so they do not show through, while the tabs it has passed slide over into the place it leaves; dropped, it slides into its new place, and Esc slides everything back, or with Alt (⌥) and ← or → on the focused tab. Request and runner tabs mix in any order; a new tab opens after the last of its kind, a duplicate beside its original. After the tabs, a square New tab button (33px inside the bar's bottom border and its own right one) holds a 16px `Plus` icon in `text-muted`. The tab bar ends with a Save button the full height of the bar: `text-muted` while the selected tab has nothing unsaved, and `text` on `raised` while it has. Both turn `selected` under the pointer (`StripButton`, its `ready` for Save with work to save). A tab's own look is `stripTab` and `STRIP_TAB_BUTTON`, classes rather than a component, as the tab holds its own dragging and keys.
- A tab can end with a flat 6px `success` dot (`dot`) when its section holds something, as the request pane's Body, Auth (any choice but No auth, so Inherit from parent too) and Scripts do, and Settings' About while there is a new version; Params and Headers show a count instead.
- A tab's count is a `CountChip`: the request's Params and Headers, the response's Headers, Cookies and Tests. The dot has an accessible name ("Has a body") and shows it as a tooltip.
- A tab's count can show a result by its background (`status`), as the response's Tests tab does: the count's pill turns `success-wash` when every test passed, `warning-wash` when some failed and some passed, and `danger` at 15% when none passed or the script could not run, with the text in the same colour. The tab itself stays plain. The status is read out and shown as a tooltip, and the count stays, so colour is never the only signal.
- A tab in a column can end with an `accent` tick (`tick`), as the environment in use does.
- In a column, a tab can start a group pinned to its foot (`end`), below a `border` line, as Settings' Extensions, Shortcuts and About do.
- Always real `<button role="tab">` elements inside a `role="tablist"` container, with `aria-selected`, so arrow-key navigation and screen readers work.

### Text

Words in one of the type styles and text colours, so that a feature never writes `type-*` or `text-*` itself.

- `variant` is the type style (`title`, `subtitle`, `body`, `strong` for `body-strong`, `small`, `label`, `label-sm`, `code`, `code-sm`); left out, the text keeps the type of what it is in. `tone` is the colour (`default` for `text`, `muted`, `faint`, `accent`, `info`, `success`, `warning`, `danger`); left out, it keeps the colour of what it is in.
- `as` picks the element: a `span` unless it is a paragraph, a heading, a list, a `pre` or a `label`. `select` makes text a developer would copy selectable.
- Truncation, alignment, wrapping and margins go on `class`.
- `textLook(variant, tone)` gives the same classes for an element that cannot be a Text, such as a `<summary>` or a bar whose words all share one look.

### Card

A box with `radius-md` on a ground, edged by a hairline: a run's figures, a code box, the runner's side panels.

- `surface` is its ground: `surface` (the default), `field` for a box of code or a URL, `raised`, `ground`, or `none`.
- `edge` is `soft` (the default, `border`), `strong` (`border-strong`, for a card floating over other content, such as a tool group) or `none`, a tinted box with no edge, such as a note.
- Padding and layout go on `class`; `as` makes it a `section`, an `aside`, a list or a `pre`.

### Bar

A strip of a pane ruled off by a hairline: the top bar, the status bar, a toolbar, a header or footer of a card, the sidebar's column.

- `edge` says which side the `border` hairline is on (`top`, `bottom`, `left`, `right`), or `none` for a strip that only takes a ground. `soft` draws it at 50%, for a line inside a panel that should not compete with the panel's edges, such as under a section's header: the request's and the response's section tabs, the bar above a response body and the console's header, which all sit on `surface`.
- `surface` gives it its own ground (`surface`, `pane`, `well`, `well-soft`, `raised`) where it differs from the pane it sits in. On `surface` and `well-soft` it also turns `field` into `field-soft`, so an input or a dropdown there needs no prop of its own.
- `alert` draws a 2px `danger` line along the bottom, over the hairline, as the top bar has while a protected environment is in use. Something else on screen says why in words or an icon.
- Height, padding and layout go on `class`; `as` makes it a `header`, `footer`, `section`, `nav`, `aside`, `li` or `dl`.

### ThemeCards

The Theme setting: System, Dark and Light, each a 150×95px miniature of Wayfare's window (`radius-md`, a `border` edge) with its name under it, 12px apart. The drawing holds the logo mark, saved requests in their method colours, the URL field and `accent` Send button, then the request beside its response. It is a sketch: a few large shapes, not every part of the window. Each drawing is in its own theme's colours, in the palette chosen for it (`darkPalette`, `lightPalette`), whichever is in use; System is dark on the left half and light on the right.

- `below` puts something under a card in place of its name, outside its label so that clicking it does not pick the card; the name is then only read out. Settings puts a 28px `ghost` `Dropdown` there, under Dark and Light, picking the palette each is drawn in (Wayfare's own, then the installed themes of that mode). System keeps its name. A `link` button, "More themes", after its icon (`Plus`), stands at the right of the setting's title and goes to Extensions.

- The chosen card has a 2px `accent` outline, 2px off it, and its name is `body-strong` in `text`; the others are `text-muted`.
- Native radio buttons: the arrow keys move and choose. Keyboard focus adds an `accent-wash` ring around the outline.

`ThemePreview` is one of these miniatures on its own, for the page of a theme, in the `palette` it is given.

### Separator and Divided

- `Separator` is one hairline between items: across a column, or `vertical` between items in a row, in `border`, or `border-strong` (`strong`) between controls, such as Test history and Export beside a runner's breadcrumb (`short`: 14px high, in the middle of the row). It is hidden from screen readers.
- `Divided` puts a `border` hairline between each of its children, edge to edge: the Tests tab's sections, a run's failures, the Settings panels, a runner's list of requests.

### Spotlight

Good news that stands out from everything around it: a new version of the app. One at a time, or nothing stands out.

- A box (`radius-md`, 12px of padding) whose ground glows with the accent from its top left corner into `accent-wash`, edged by the accent at 55% (`spotlight` in `globals.css`).
- An `lg` `accent` IconBadge, the title in `subtitle` over a line about it, and its actions at the right, `sm`, 8px apart.
- `band` is the head of a dialog: from edge to edge, with 16px of padding and a line only under it.

### IconBadge

An icon on a tile of its tone's wash: what a thing is, or how something went.

- Square (`radius-md`) for what a thing is: a runner's folder or collection (`md`, 36px). `round` for how something went: a run's outcome (`md`), a failed send (`lg`, 40px).
- `tone` is `neutral` (`muted` on `selected`), `success`, `warning` or `danger`, each on its own wash. `accent` is `accent-ink` on the accent itself, for a `Spotlight`.
- The icon is its child; its meaning is said in words beside it.
- `picture` is the address of the thing's own icon, such as an extension's, which fills the tile. The child is shown while there is none, or when it cannot be loaded.

### Kbd

One key of a shortcut, as a key cap: `code-sm` in `text-muted`, a `border` edge with `radius-sm`, 4px across. In the shortcut list, and at the end of the top bar's search field.

### ListRow

`listRow(size, mark)` is the look of a row in a list that acts when clicked, a class as the row may be a `<button>`, a `<summary>`, an `<li>` or an option. It washes `row-hover` under the pointer and takes the full ring on focus.

`ListRowButton` is that row as a `<button>`, taking `size` and `mark`; its layout goes on `class`, and `role`, `aria-*` and the handlers pass through, so a row can also be a tab. Use the `listRow` class where the row is not a button.

- Sizes: `row` (a saved request, folder or history entry: 26px, inset with `radius-sm`), `tool` (a tool at the foot of the sidebar: 32px, full width, `small`), `item` (an entry in a dialog's own list, such as an environment, `radius-md`), `add` (a place to add one more: a dashed `border` edge), `option` (the command palette: 30px, `radius-sm`), `step` (a request in a runner's list: at least 44px, full width, lined by a `Divided` list).
- Marks: `current` (by `aria-current`) and `selected` (by `aria-selected`) take `selected`; `lifted` fades a row being dragged to 40%.

### Track

A thin rounded bar of `selected` holding `TrackFill`s: a phase of a send's timing, the share of tests passed, a step's time beside the slowest.

- 6px (`md`, the default) or 4px (`sm`). `danger` tints the track with `danger-wash`, for a share whose rest failed.
- A `TrackFill` takes a `tone`: a status (`accent`, `success`, `warning`, `danger`), `neutral` (`border-strong`), or a timing phase (`dns`, `tcp`, `tls`, `waiting`, `download`). Its place and width are worked out at runtime, so they come in `style`; it is at least 2px, so a very short phase can still be seen.
- `TrackSegment` is one step of a run in the live progress bar, in its state's tone, with `empty` (`selected`) for one not reached and `skipped` (`border`) for one a stop left unsent: 10px high, or 6px (`thin`) where several iterations share the height of one.

### Disclosure

A button that folds what follows it: a 12px chevron in `text-faint`, pointing down while open and right while folded, then its label. It says `aria-expanded` and names what it folds with `aria-controls`. The Tests tab's sections and a foldable Panel's title use it.

### Highlight

Marks the setting a search or a link opened at: `radius-md`, blinking twice in an accent tint, then staying on `selected` (`blink`; with reduced motion it is on `selected` at once).

### HtmlPreview

An HTML response's Preview: the page in a sandboxed frame on a white ground, with "Loading preview…" over it until it has loaded. When the page has pictures on other servers, which its policy keeps out, a strip above it (`pane`, a `border` edge below, `small` `text-muted`) says "Images from other servers are not shown." with a Show images link; the reason is its tooltip. Show images lets pictures over HTTPS in, for that page only; styles and fonts from other servers stay out.

### BodyPreview

A picture or a PDF from a response, in the response's Preview, which such a body opens in. It sits on `well`, 12px in from each edge. A picture is centred and fits the pane, never larger than its own size; a PDF fills the pane in the webview's own viewer. While it loads, `text-faint` "Loading preview…" with a spinner covers it, as for an HTML preview; if it cannot be drawn, a `text-muted` sentence says so. Go serves it from the app's own copy (`/bodies/<id>`), with a policy that loads nothing else; SVG is never drawn, as it can hold a script.

### UrlField

The URL bar's field: the method's picker and the URL in one `field` box, with each `{{variable}}` as a chip in `accent` on `accent-wash`, or, when no environment or script gives it a value, in `danger` on `danger-wash` with a wavy underline. The address is in `text`, the query's names and signs (`?limit=`) in `text-soft`, and its values in `brand`, with no chip. The highlight is a copy of the text behind a transparent input, kept in step as it scrolls. While a `{{name}}` is typed it shows a VariableList under the field, and the rest of the chosen name in `text-faint` at the caret, pushing any text after it along.

### VariableList

Up to three variable names that start with what is typed after `{{`, in a Floating of at least 192px: `option` rows in `code`, the chosen one `selected`. The arrow keys move it, Tab, Enter or a click writes it with its `}}`, and Escape closes it. The field keeps the focus. It is fixed to the window, so a table cannot clip it, and opens over the field when there is no room under it.

### VariableInput

An Input that takes variables, for keys, values (`cell`) and the token: each `{{name}}` is a chip as in the UrlField (`danger` with a wavy underline when no environment gives it), drawn by a copy under the transparent input, except while the token is hidden. It shows a VariableList, and the rest of the chosen name in `text-faint` at the caret. `endRoom` leaves 32px at the right for a button over it, such as the token's eye.

### TextButton

A button that reads as the text it holds, such as a request's name in a row a click picks: no frame or fill, only the focus ring (`radius-sm`). Its words take their look from `Text`.

### BarButton

A button in the status bar, in the bar's own `small` `text-muted`, turning `text` under the pointer. `warning` keeps it in `warning`, for a state to put right, such as "TLS certificates not verified". `accent` fills it with `accent`, its words in `accent-ink`, for news to act on: a new version of the app.

### CaptionButton

Minimise, maximise or close at the end of the top bar on Windows and Linux, where the window has no frame: 46px wide, as tall as the bar, a 16px icon in `text-muted`, turning `text` on `selected` under the pointer; `close` turns `ground` on `danger`.

### Floating

A raised box that opens under what opened it, such as the command palette's list: `raised`, a `border-strong` edge, `radius-md`, 4px inside, above everything else (`z-overlay`), growing in as it opens. Its place and size come from `class`. With `badge`, it is 12px in at the sides and 4px at the top and bottom, a line of text high: the badge over the foot of a response body shown in part: while the rest is read, a spinner and "Loading 32.0 MB of 50.0 MB…" in `text`; then "Showing 32.0 MB of 50.0 MB. Save the body to read the rest." if it did not all fit, or the error and a Try again link, at least 288px wide, centred at the foot of the body, 4px above its bottom edge, gone once the whole body is shown. With `around` it only fades in, starting just after the field it opens around grows and ending with it, as the command palette's does.

### DropLine

Where a row being dragged will land: a 2px `accent` line with `radius-full` across the list, 8px in from each side. Used by the runner's list of requests.

