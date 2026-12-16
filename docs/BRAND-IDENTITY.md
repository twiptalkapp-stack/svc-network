# SVC brand identity

Status: implemented in this repository. The approved identity is a standalone
geometric SVC emblem, the full **SVC** wordmark and the exact tagline
**INDEPENDENT. PERMISSIONLESS. VERIFIABLE.**

Shared source artwork lives in [`assets/brand/`](../assets/brand). Link or copy
those files; do not redraw the mark in another directory.

## Which asset to use

| Context | File | Notes |
|---|---|---|
| Light background | [`svc-lockup-on-light.svg`](../assets/brand/svc-lockup-on-light.svg) | Navy wordmark and tagline, accessible blue gradient. |
| Deep navy background | [`svc-lockup-on-dark.svg`](../assets/brand/svc-lockup-on-dark.svg) | White wordmark, light tagline, gradient emblem. |
| One-colour or limited palette | [`svc-lockup-monochrome.svg`](../assets/brand/svc-lockup-monochrome.svg) | `currentColor`; set colour in CSS or the host application. |
| Standalone mark | [`svc-emblem.svg`](../assets/brand/svc-emblem.svg) | Canonical approved gradient, transparent background. |
| Standalone mark on deep navy | [`svc-emblem-on-dark.svg`](../assets/brand/svc-emblem-on-dark.svg) | Gradient refined for at least 3:1 on `#07152F`. |
| Standalone mark on light | [`svc-emblem-on-light.svg`](../assets/brand/svc-emblem-on-light.svg) | Gradient refined for at least 4.5:1 on white. |
| Monochrome mark | [`svc-emblem-monochrome.svg`](../assets/brand/svc-emblem-monochrome.svg) | `currentColor`, transparent background. |
| App icon | [`svc-app-icon.svg`](../assets/brand/svc-app-icon.svg) | Solid deep navy rounded square, 512 viewBox. |
| Maskable app icon | [`svc-app-icon-maskable.svg`](../assets/brand/svc-app-icon-maskable.svg) | Full-bleed navy, mark inside the central safe zone. |
| Favicon | [`svc-favicon.svg`](../assets/brand/svc-favicon.svg) | Compact solid mark for 16/24/32/48 px. |
| Raster icons | [`png/`](../assets/brand/png) and [`favicon.ico`](../assets/brand/favicon.ico) | Generated from the SVGs by `scripts/brand/render-assets.py`. |

Raster files: `favicon-16.png`, `favicon-24.png`, `favicon-32.png`,
`favicon-48.png`, `app-icon-180.png`, `app-icon-192.png`, `app-icon-512.png`,
`app-icon-maskable-512.png`, the emblem PNGs and 1200 px lockup PNGs.

## Palette

| Token | Hex | Role |
|---|---|---|
| Deep navy | `#07152F` | App icon and dark-surface background |
| Ink navy | `#101B35` | Wordmark on light backgrounds |
| Slate | `#263957` | Tagline on light backgrounds |
| Frost | `#F4F8FF` | Wordmark on deep navy |
| Pale blue | `#A9C2E8` | Tagline on deep navy |
| Cyan | `#12DCEB` | Gradient start, favicon fill, accent |
| Electric blue | `#087BFF` | Gradient midpoint |
| Deep blue | `#1239C8` | Approved gradient end and light-surface gradient |
| Bright blue | `#1E5BFF` | Dark-surface gradient end |

Contrast against the intended background:

| Pair | Ratio |
|---|---|
| Ink navy on white | 17.07:1 |
| Slate on white | 11.63:1 |
| Frost on deep navy | 17.04:1 |
| Pale blue on deep navy | 10.00:1 |
| Cyan on deep navy | 10.77:1 |
| Electric blue on deep navy | 4.57:1 |
| Bright blue on deep navy | 3.45:1 |
| Approved deep blue on deep navy | 2.11:1 |
| Light-surface gradient on white | 4.72:1 to 8.59:1 |

The approved source gradient ends at `#1239C8`. On `#07152F` that stop is only
2.11:1, so the dark-surface emblem and lockup end at `#1E5BFF` instead. This is
a legibility refinement, not a palette change. The light-surface gradient uses
`#0A6FE8`, `#0B57D0` and `#1239C8`, each at least 4.72:1 on white. Use the
monochrome assets when a single ink is required.

## Clear space and minimum sizes

- Keep clear space equal to at least 25% of the emblem height on every side.
- Use the standalone emblem at 24 px or larger on screen.
- Use the full lockup at 240 px wide or larger. Below that, use the emblem.
- The compact favicon is tested at 16, 24, 32 and 48 px. It is a small-size
  derivative of the emblem, not a replacement for the standalone mark.
- Do not stretch, rotate, outline, add shadows or recolour the gradient.

## Typography

The wordmark is vector text inside the SVG, set in Arial/Helvetica at weight
800 with tight tracking. The tagline is weight 600, uppercase, with wide
tracking. Do not retype the wordmark or tagline as live product text when the
SVG can be used. If a host cannot render SVG, use the 1200 px PNG lockups.

The tagline is fixed. Copy it exactly, including the three full stops:
`INDEPENDENT. PERMISSIONLESS. VERIFIABLE.`

## Accessibility

- Use the alt text `SVC — INDEPENDENT. PERMISSIONLESS. VERIFIABLE.` for the
  full lockup. Use `SVC emblem` for the standalone mark.
- Prefer the light-surface or dark-surface asset that matches the background.
  Do not place the approved gradient on a background where its light or dark
  end disappears.
- The monochrome assets inherit `currentColor`, so they work with forced
  colours, high-contrast modes and single-colour print.
- The favicon and app icon keep a solid background; do not make them
  transparent.

## Surfaces in this repository

| Surface | Where the identity is applied |
|---|---|
| Official docs and landing page | `README.md` lockup and this page |
| Wallet | `svc-wallet help` banner through `node/internal/branding` |
| Validator node | `svc-node help` banner through `node/internal/branding` |
| Validator supervisor | `svc-validator help` banner through `src/brand.rs` |
| Explorer | Not present in this repository; no explorer app was invented |
| Official website | Not present in this repository; `README.md` and `docs/` are the official text surfaces |
| Windows GUI | Planned only in `docs/WINDOWS-GUI-PLAN.md`; no GUI exists to brand |

## Regenerating rasters

```sh
python3 -m pip install cairosvg pillow
python3 scripts/brand/render-assets.py
```
