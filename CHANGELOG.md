# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.10.0] - 2026-11-30

The `Git` panel reaches commit details and keeps every section navigable in the
two-column layout; the split diff wraps long lines instead of breaking the
columns.

### Added

- `Git`: `Enter` on a `History` commit opens a full-page detail with the short
  hash, author, date, subject, message body, totals and the diff of every file.
  `esc` or `Enter` returns to the list and the arrows scroll the detail.
- `Git`: loading and failure states for the commit detail, with stale answers
  discarded.

### Changed

- `Git`: switching to `Ramas`, `Stash` or `Historial` recalculates the layout,
  so the keyboard, the wheel and the mouse use the active section's cursor and
  scroll. `esc` restores the two-column shape when returning to `Cambios`.
- The split diff wraps lines wider than a column into continuation rows, keeps
  the gutter blank and the line tint, and never clips the text. The hunk spans
  follow the wrapped rows, so the cursor, the click and the staging stay
  aligned with the draw.
- `github.com/charmbracelet/x/ansi` is now a direct dependency for ANSI-aware
  wrapping; it was already in the module graph.

### Fixed

- The split diff no longer overflows its column when the exact content of a
  side has a line wider than the column.

## [0.9.0] - 2026-11-30

A visual redesign of the TUI around the Tokyo Night palette, plus a Git panel
that keeps the worktree changes and the prepared ones in separate lists.

### Added

- A centred header with the repository path and the version, numbered tabs
  (`1 Files`, `2 Git`, `3 Docker`) and global controls on the right.
- A contextual status bar with the active module, its counters and shortcuts,
  plus a floating pill toast for notices and errors.
- `Files`: explorer header with a counter, a permanent filter row, a tree with
  chevrons and per-extension dots, full-width selection, and a preview header
  with the lexer, line count and size.
- `Files`: metadata footers for the tree and the editor, with contextual
  shortcuts and the preview rendering details.
- `Git`: stacked `CAMBIOS` and `PREPARADOS` lists. A partially staged file
  appears in both, empty groups are hidden, and `Enter` opens the diff of the
  side that owns the entry.
- `Git`: underlined sub-tabs, a one-cell divider between the list and the diff,
  hunk headers with a tinted band, and floating rounded modals.
- `Docker`: a frameless table with uppercase headers, state and health dots,
  full-width selection and a technical footer.

### Changed

- The base panels no longer draw boxes: hierarchy comes from backgrounds,
  spacing and one-cell dividers. Rounded borders are reserved for modals,
  toasts and overlays.
- The Tokyo Night palette is the default: canvas `#0f111a`, header `#161926`,
  selection `#1e2538`, divider `#1f2335`, text `#d8dee9`, muted `#565f89`,
  blue `#7aa2f7`, green `#9ece6a`, red `#f7768e` and purple `#bb9af7`.
- The Git cursor skips group headers, and the mouse cannot select them either.
- The version is injected from `main` and shown in the header.

### Fixed

- The Git footer and the status bar use singular or plural when counting
  prepared files.
- The Git counters distinguish worktree changes from prepared ones.

## [0.8.1] - 2026-11-20

The `Git` panel catches up with changes made outside the TUI.

### Fixed

- The `Git` panel now notices changes made outside the TUI, by an external editor
  or an agentic harness: while the tab is visible it re-reads the working tree
  once per second instead of only on `r` or on its own writes. The poll marks
  nothing as loading, so the header and the status bar spinner stay still, and
  it is dropped when a write is in flight. A read that answers the same snapshot
  changes nothing, and a failed read never replaces the last good status.
- The open diff reloads after such a change, and a reload that answers the same
  diff keeps the cursor and the marked hunks, so staging by hunks is not lost.

## [0.8.0] - 2026-11-19

Exact highlighting for the side-by-side diff, read from the real content of each
side.

### Added

- The side-by-side diff is highlighted from the real file content: each side is
  resolved from `staged` (the index against the worktree for `git diff`, `HEAD`
  against the index for `git diff --cached`). A multi-line construct such as a
  raw string keeps its colour because the whole file is tokenised at once.
- An approximate-highlight notice names the reason when a side has no exact
  content: a binary file, a truncated file, or a path missing from the revision.
- Blobs are read per revision (`git show :path` / `HEAD:path`), bounded to 1 MiB
  and 2000 lines per side, so one file reserves at most twice that limit.

### Changed

- A rename reads its pre-image from `Diff.OrigPath`. A new or deleted file leaves
  the missing side without exact content instead of failing the render.
- The highlight cache key includes the exact mode and a read counter, so a late
  answer invalidates the preview instead of leaving it stale.

### Fixed

- `--version` reported `tui-editor 0.6.0` on the v0.7.0 tree; the default version
  now matches the release.

## [0.7.0] - 2026-11-19

Two-column Git panel: framed columns, splitter, collapsible list and a
side-by-side diff.

### Added

- The `Git` panel shows the change list and the diff preview side by side in
  `Cambios` and `Diff` when the panel is at least 100 cells wide; below that it
  falls back to one column without losing content.
- Each Git column is drawn in its own rounded frame, with a header that names it
  and counts its rows.
- The shared border between the columns is draggable with the mouse, and
  `shift+left` / `shift+right` move it two cells per press. The chosen width is
  persisted in `git_list_width` (`0` = automatic, 40 %).
- `H` collapses the change list: the diff takes the whole width and the list
  keeps its cursor and offset. The state is persisted in `git_list_collapsed`.
- `L` toggles between one and two columns. `git_layout` (`split` / `single`)
  persists the choice in `config.json`, preserving the theme, the key overrides
  and the tree layout of the file.
- Click and wheel act on the column under the pointer: the list moves its cursor
  and the preview moves the hunk cursor without changing the selected file.
- Wide previews render the diff side by side: old lines on the left, new lines on
  the right, numbered on both sides and highlighted per column. Below 52 cells of
  preview the unified render is kept.
- The diff body is highlighted with the Chroma lexer of the file, keeping the
  gutter and the `+`/`-` markers; a file without a lexer stays plain.
- `--print-config` and `--init-config` report `git_layout`, `git_list_width` and
  `git_list_collapsed`.

### Changed

- `git_layout`, `git_list_width` and `git_list_collapsed` are written together,
  preserving the rest of the file.
- Syntax highlighting moved to `internal/tui/common` so the editor and the Git
  panel share the lexer cache.

## [0.6.0] - 2026-11-19

Resizable and collapsible file tree.

### Added

- The shared border of the `Files` tab is draggable with the mouse: the tree
  width follows the pointer, clamped so both panels keep a minimum, and the new
  width is saved on release.
- `F2` and the `[<]`/`[>]` button of the tab row collapse and expand the tree.
  Collapsing hands the whole width to the editor and moves the focus there while
  the tree keeps its cursor, filter and expanded folders.
- `shift+left` / `shift+right` resize the tree two cells per press.
- `tree_width` and `tree_collapsed` in the JSON configuration persist the layout.
  They are written when the layout changes, creating the file when missing and
  preserving the theme and key overrides of an existing one.

### Changed

- `--print-config` also prints `tree_width` and `tree_collapsed`, and
  `--init-config` writes both fields in the base file.

### Fixed

- The `config` action test used `F2`, which now belongs to the tree toggle.

## [0.5.0] - 2026-11-19

Configurable themes and keybindings.

### Added

- Theme catalog with Tokyo Night (default), Catppuccin Mocha, Dracula and
  Gruvbox Dark. `--theme`, `TUI_EDITOR_THEME` and `--list-themes` select the
  palette; the preview highlighting follows the same Chroma style.
- Optional JSON configuration at `os.UserConfigDir()/tui-editor/config.json`,
  overridable with `--config` and `TUI_EDITOR_CONFIG`. It is validated strictly
  and resolved as `flags > env > file > defaults`.
- Configurable keybindings for the root, file tree, editor, Git and Docker
  scopes. `--list-keys` prints every action, its scope, its defaults and
  whether it can be overridden.
- Help overlay, status bar and panel footers render the effective keys.
- `config.example.json` template with an example theme and key overrides; it is
  never loaded automatically.
- `--init-config` writes a minimal base file (`theme: tokyonight-night`,
  `keys: {}`) to the resolved path and exits; `--force` allows overwriting an
  existing file.
- `--print-config` prints the resolved configuration as JSON (`config_path`,
  `theme`, `keys`) and exits without starting the TUI.
- A global `config` action (default `,`) that opens a read-only overlay with the
  loaded file, the active theme, the key overrides and a restart notice.

### Changed

- `internal/tui/styles` is now a theme catalog; `styles.Apply` rebuilds every
  token and the Chroma style used by the preview.
- Key handling is centralized in `internal/tui/keymap`; components receive the
  registry through `Deps`.
- Modal actions and `ctrl+c` remain fixed to avoid locking the user out.
- The help overlay and the status bar list the new `config` action generated from
  the registry.

### Fixed

- `git_up`/`git_down`, `docker_up`/`docker_down` and the Docker logs actions now
  match their names: `j`/`down` moves down and `k`/`up` moves up.

## [0.4.0] - 2026-11-19

UI improvements: clickable tabs, syntax highlighting while editing, panel
frames, and a Docker panel scoped to the open project.

### Added

- The top tabs (`Files`, `Git`, `Docker`) respond to the mouse. A click lands
  exactly on the drawn label and goes through the same path as the `1`/`2`/`3`
  keys, so the focus rules and the Docker ticker are unchanged.
- The Docker panel lists only the containers of the open project by default,
  matched through the compose `working_dir` label with the project name as a
  fallback. `a` toggles between the project and every container, keeps the
  selected one and names the mode in the title and the footer.
- The draft keeps its syntax highlighting while editing: gutter, colours and
  tab expansion now come from the same lexer and formatter as the preview.
- A visible caret in the draft, with its position in the header, wheel
  scrolling and click-to-position.
- Every panel sits in a rounded frame; the focused one uses the accent colour.

### Changed

- All colours and style tokens live in `internal/tui/styles`, replacing six
  duplicated private style structs scattered across the components.
- The editor opens the draft on the first line instead of the last one.

### Fixed

- A click in the editor landed `treeW` columns and two rows away from the
  pointer: the root router passed absolute terminal coordinates to a component
  that reads them as panel-relative.

## [0.3.2] - 2026-11-19

Installer update fix.

### Fixed

- The installers now replace the binary through a staged file and an atomic
  rename. Updating while `tui-editor` was running previously failed with
  `ETXTBSY` ("text file busy") and a confusing error after the download had
  already succeeded; the running process now keeps working and the next launch
  uses the new version. Windows uses the same pattern because it refuses to
  overwrite a running `exe`. An interrupted install no longer leaves a
  half-written executable behind.

## [0.3.1] - 2026-11-19

One-line installation for every supported platform.

### Added

- `scripts/install.sh` for Linux and macOS: detects the platform, resolves the
  latest release without the GitHub API, downloads the matching archive, verifies
  its SHA-256 against `checksums.txt` and installs to `/usr/local/bin` (root) or
  `~/.local/bin`.
- `scripts/install.ps1` for Windows: same flow with `amd64`/`arm64` detection,
  checksum verification, install into `%LOCALAPPDATA%\Programs\tui-editor` and
  user `PATH` registration.

### Changed

- The README separates the requirements for running the static binary from the
  requirements for developing the project, and documents building from source
  with the ldflags that inject the version.

### Fixed

- The README download snippet pointed at `releases/latest/download/<asset>`,
  which cannot work because the asset name embeds the version.

## [0.3.0] - 2026-11-18

Docker panel and release/documentation tooling.

### Added

- Docker panel backed by the modular Moby client: container list with name,
  image, state, health and ports.
- One-shot `stats` sample and paginated `logs` (`Tail=100`, `Follow=false`) for
  the selected container.
- `start`, `stop` and `restart` actions behind an explicit confirmation.
- Lazy polling: the ticker only runs while the Docker tab is visible; a hidden
  tab issues no daemon calls and reserves no memory.
- GoReleaser config, a tag-driven release workflow, a VHS demo, `CONTRIBUTING.md`
  and `SECURITY.md`.
- `--version` now reports the injected commit alongside the version in release
  builds.

## [0.2.0] - 2026-11-18

Interactive Git and fast in-TUI editing.

### Added

- Interactive Git panel: per-file and per-hunk staging, multiline commits, branch
  create/delete/merge, stash push/pop, conflict resolution (`ours`/`theirs`/abort)
  and `fetch`/`pull`/`push`.
- In-TUI editing of the open file with `ctrl+s`, saving against the last read so
  external changes are never overwritten; a pending draft survives navigation
  and warns before quitting.
- External editor launch (`E`/`ctrl+e`) resolved with `exec.LookPath`, run without
  a shell and with the absolute file path.
- Syntax-highlighted preview with line numbers, scrolling and binary/size
  detection.

## [0.1.0] - 2026-11-18

First runnable MVP.

### Added

- Bilingual-ready Bubble Tea shell: alternate screen, mouse support, root tabs,
  focus handling, help overlay, spinner, error toasts and status bar.
- Safe filesystem adapter with file tree, ignores, path validation against the
  repository root and bounds on entries and depth.
- Read-only Git adapter (status, diff, branches, log) using the native binary
  with `--porcelain=v2 -z`, no shell and no human-output scraping.
- Fast preview with Chroma syntax highlighting and diff rendering.
- `--version`, `--repo`, `--editor`, `--docker-host` and `--debug-log` flags.
- Hexagonal layout (`domain`, `ports`, `adapters`, `tui`) with `main` as the
  composition root, plus shared fakes for tests.

[Unreleased]: https://github.com/MiguelFPP/tui-editor/compare/v0.10.0...HEAD
[0.10.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/MiguelFPP/tui-editor/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/MiguelFPP/tui-editor/compare/v0.3.1...v0.4.0
[0.3.2]: https://github.com/MiguelFPP/tui-editor/commit/a9896df
[0.3.1]: https://github.com/MiguelFPP/tui-editor/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/MiguelFPP/tui-editor/commit/954fcf4
[0.2.0]: https://github.com/MiguelFPP/tui-editor/commit/cb7629a
[0.1.0]: https://github.com/MiguelFPP/tui-editor/commit/0dd4538
