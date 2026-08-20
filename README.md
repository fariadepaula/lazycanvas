# lazycanvas

A terminal UI for [Canvas LMS](https://www.instructure.com/canvas), built for students who would rather check their courses, assignments, grades, and files from a keyboard-driven TUI than from a browser tab.

It is modeled directly on [lazygit](https://github.com/jesseduffield/lazygit) and [lazydocker](https://github.com/jesseduffield/lazydocker): the same panel-based layout, the same colored active-border convention instead of inverted highlight blocks, the same bottom keybinding legend that changes with context, and the same philosophy of surfacing everything through single keystrokes rather than menus. lazycanvas is in fact built on [gocui](https://github.com/jesseduffield/gocui), the same terminal UI library lazygit itself uses, so a lot of its look and feel comes for free rather than being reverse-engineered.

## What it does

- Lists your active courses, and the assignments for whichever course you select.
- A cross-course to-do panel merges everything due soon across every course into one view.
- A detail panel shows the full description, due date, points, and submission status for whatever assignment is selected.
- A shared filter (`/`) narrows courses, assignments, and the to-do list at the same time.
- A course files browser (`f` on a course) lets you check off files and download them in bulk to a folder named after the course.
- A grades overlay (`g`) shows your current score per course.
- Works offline: the last successful sync is cached to disk, so the app has something to show immediately on launch and falls back gracefully if the network or the Canvas API is unavailable.

## Installation

```
go install github.com/fariadepaula/lazycanvas@latest
```

or clone and build locally:

```
git clone git@github.com:fariadepaula/lazycanvas.git
cd lazycanvas
go build -o lazycanvas .
```

lazycanvas renders its status icons with [Nerd Font](https://www.nerdfonts.com) glyphs. Without a patched Nerd Font active in your terminal, those icons will render as boxes/tofu instead of the intended symbols — everything else still works.

## Setup

On first launch, if no config file is found, lazycanvas opens a setup screen asking for your institution's Canvas URL (e.g. `https://yourschool.instructure.com`) and a personal access token (generated from Canvas under Account > Settings > New Access Token). It saves these to a config file and starts syncing immediately — no manual file editing required.

That file is written to `config.yml` under your OS's standard config directory (`~/.config/lazycanvas` on Linux, `~/Library/Application Support/lazycanvas` on macOS, `%AppData%\lazycanvas` on Windows), with `0600` permissions since it holds an access token. A `config.yml` in the current working directory is also honored and takes priority, which is mainly useful for local development.

## Keybindings

The footer at the bottom of the screen always shows the keys relevant to whatever panel or overlay currently has focus. The full reference is also available in-app via `?`. The global keys:

| Key | Action |
| --- | --- |
| `Tab` / `1`-`4` | Cycle or jump directly between panels |
| `j` / `k`, arrows | Move selection within a panel |
| `Enter` | Context-dependent: open a course, open an assignment in the browser, expand the detail panel |
| `/` | Open the shared filter |
| `f` | Browse and download files for the selected course |
| `g` | Toggle the grades overlay |
| `s` | Force a sync |
| `?` | Toggle the keybinding help overlay |
| `q` / `Ctrl+C` | Close whatever overlay is open, or quit if nothing is |

## Implementation notes

- **Language and library**: Go, using `gocui` for the terminal UI. lazycanvas depends on an unreleased, tcell-based revision of gocui (rather than the last tagged, termbox-based release) because it needs real per-view `FrameColor`, `TitlePrefix`, and `Tabs` support to reproduce lazygit's border and title styling faithfully.
- **Canvas API client** (`internal/canvas`): a thin REST client that authenticates with a bearer token and transparently follows Canvas's `Link`-header pagination (`rel="next"`) until a full result set is collected, regardless of how many pages the API splits it into.
- **Offline-first data flow**: every sync (courses, assignments, to-do) writes to a local JSON cache under the same config directory as `config.yml`. On launch, cached data renders instantly while a background sync refreshes it; if the sync fails, the cache is what stays on screen instead of an error page.
- **Layout** (`internal/ui`): the four content panels are laid out in two passes on every `gocui` layout call — first every view is created, then content is populated — since some content (like the to-do panel triggering a detail-panel refresh) reaches across into other panels that must already exist.
- **Filtering**: a single shared filter query applies across courses, assignments, and the to-do list at once, rather than being scoped per panel, so narrowing down to one topic doesn't require repeating the same search three times.
- **Modals**: detail expansion, help, course files, grades, the first-run setup form, and the download-result popup are all centered overlays sharing a common set of layout and keybinding helpers, with guards to make sure global keys (like `q` or `Tab`) act on whatever overlay is open instead of leaking through to the panel underneath it.
- **Downloads**: checking files and pressing `Enter` closes the files modal immediately and downloads in the background; a popup announces the result (with per-file success/failure) the moment it actually finishes, rather than requiring the modal to stay open for the duration of the download.
- **Testing**: most of the UI logic is covered by tests running against a headless `gocui` instance (`gocui.NewGuiOpts{Headless: true}`), which makes it possible to exercise real modal, cursor, and rendering logic without an actual terminal attached.

## Status

This is a personal project built for my own coursework, not an official Instructure or Canvas product.
