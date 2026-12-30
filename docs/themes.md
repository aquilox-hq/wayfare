# Themes

A theme gives Wayfare its colours. This guide is for people who use themes and for those who make them.

## Using a theme

Open Settings (⌘/Ctrl ,) → Extensions. Choose Themes above the list, which then shows the themes of Wayfare's catalogue. Open one and press Install, then Use theme.

To install a theme that you were given as a file, press From file at the top right and drop its `theme.json`.

An installed theme is also in Settings → Appearance, in the list under the Dark or the Light card. Uninstall it on its page in Extensions. Wayfare's own colours then take its place.

A theme holds only colours. It cannot run anything.

## Making a theme

A theme is one JSON file, `theme.json`:

```json
{
  "type": "theme",
  "version": 1,
  "id": "my-theme",
  "name": "My Theme",
  "minAppVersion": "1.1.0",
  "tags": ["blue", "calm"],
  "icon": "icon.webp",
  "meta": {
    "publisher": "Jane Doe",
    "version": "1.0.0",
    "description": "Quiet blues for long evenings.",
    "license": "MIT",
    "homepage": "https://example.com/my-theme",
    "released": "2026-12-26"
  },
  "mode": "dark",
  "colors": {
    "ground": "#2e3440",
    "surface": "#292e39",
    "raised": "#3b4252",
    "selected": "#434c5e",
    "border": "#3b4252",
    "text": "#e5e9f0",
    "text-muted": "#b3bccb",
    "accent": "#88c0d0",
    "accent-ink": "#2e3440",
    "success": "#a3be8c",
    "warning": "#ebcb8b",
    "danger": "#e08790",
    "info": "#8fbcbb"
  }
}
```

To try it, install it from the file. After a change, install it again: Wayfare asks before it replaces the earlier one.

### Fields

| Field | Needed | What it is |
|---|---|---|
| `type` | yes | `theme` |
| `version` | yes | The version of this format, `1` |
| `id` | yes | `a-z`, `0-9` and single hyphens, up to 60 characters. No other theme may have it |
| `name` | yes | Up to 60 characters |
| `minAppVersion` | yes | The oldest Wayfare that the theme works with. That version and every later one can use it |
| `mode` | yes | `dark` or `light`. For both, make two themes |
| `tags` | no | Up to 10 words, which the search in Extensions looks at |
| `icon` | no | A WebP or PNG of up to 256 KB (see [The icon](#the-icon)): a path in the theme's folder or an `https` address. A theme installed from a file can only use an address |
| `images` | no | Up to 5 PNG or WebP pictures of up to 1 MB, as paths in the theme's folder. Only a theme in the catalogue shows them |
| `meta.publisher` | yes | Who made it |
| `meta.version` | yes | The theme's own version, three numbers. Raise it with each change, so that people are offered the update |
| `meta.description`, `meta.license` | no | One line each |
| `meta.homepage` | no | An `https` address |
| `meta.released`, `meta.updated` | no | Dates, such as `2026-12-26` |

### The icon

The icon stands beside the theme's name in Extensions, about 40 pixels wide. Make it a square of 128×128 pixels, so that it is sharp on every screen, with a transparent background if its corners are round. Look at it at its small size, on a dark and on a light background.

| Format | Taken | When to use it |
|---|---|---|
| WebP | yes | The best choice: a file of about 3 KB |
| PNG | yes | When you cannot make a WebP. The same icon is about 17 KB |
| SVG | no | Every released Wayfare leaves out a theme whose icon is an SVG, so export it as a WebP |

`cwebp`, a free tool from Google, makes a WebP from a PNG:

```sh
cwebp -q 90 -alpha_q 100 icon.png -o icon.webp
```

If the theme is named after a product, draw a picture of your own that calls it to mind. Do not use the product's logo, as it belongs to its owner.

### Colours

A colour is written as `#rrggbb`. Only `scrim` may have two more digits for how much shows through, as in `#0000008c`.

These 13 are needed:

| Colour | Where it is |
|---|---|
| `ground` | The page background |
| `surface` | Sidebars and toolbars |
| `raised` | Menus and cards |
| `selected` | The chosen row or tab |
| `border` | Lines between parts |
| `text` | The main text |
| `text-muted` | Labels and other quieter text |
| `accent` | Send, checked boxes, variables |
| `accent-ink` | Text on `accent` |
| `success`, `warning`, `danger`, `info` | How something went |

The others may be left out. Wayfare then makes them from the 13, or uses its own:

| Colour | Left out, it is |
|---|---|
| `pane` (the request), `well` (the response), `field` (text fields) | `ground` |
| `well-soft` (the work area of a dialog) | `well` |
| `field-soft` (a field on a toolbar) | `field` |
| `selected-hover`, `border-strong`, `text-faint`, `accent-wash` | made from the colour it is named after |
| `scrim` (over the app, behind a dialog) | Wayfare's own |
| `method-get`, `method-post`, `method-put`, `method-patch`, `method-delete`, `method-options` | Wayfare's own |
| `timing-dns`, `timing-tcp`, `timing-tls`, `timing-waiting`, `timing-download` | Wayfare's own |

`text` must be easy to tell from `ground`, `surface` and `raised`, with a contrast of at least 3:1, or the theme is refused.

## Adding a theme to the catalogue

The catalogue is the folder `extensions/` of this repository.

1. Put the theme in `extensions/theme/<id>/theme.json`, with its icon and images beside it. The folder has the name of the `id`.
2. Run `go test ./internal/core/catalogue -update`. It checks the theme and writes `extensions/index.json`, the list that the app reads. Never edit that file by hand.
3. Try it in the app: `wails3 dev` lists what is in this folder, not what is on GitHub.
4. Open a pull request. Say where the colours come from, if they are not your own, and check that their license allows it.

Once it is merged, the theme is in everyone's list within minutes. No release of Wayfare is needed. A theme that is taken out of the catalogue stays on the computers that have it.
