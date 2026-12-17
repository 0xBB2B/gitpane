<div align="center">

<img src="docs/logo.svg" width="112" alt="Gitpane logo">

<h1>Gitpane</h1>

<p><strong>Keep an eye on Git, right in your terminal</strong></p>

<p>Lightweight, fast, and mouse-friendly<br>A single binary that just works on macOS, Linux and Windows</p>

[![Release](https://img.shields.io/github/v/release/0xBB2B/gitpane?style=flat-square&color=7aa2f7&label=release)](https://github.com/0xBB2B/gitpane/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/0xBB2B/gitpane/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/0xBB2B/gitpane/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/0xBB2B/gitpane?style=flat-square&color=00ADD8&logo=go&logoColor=white)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/0xBB2B/gitpane?style=flat-square)](https://goreportcard.com/report/github.com/0xBB2B/gitpane)
[![License](https://img.shields.io/github/license/0xBB2B/gitpane?style=flat-square&color=9ece6a)](LICENSE)

<p>
  <a href="README.md">简体中文</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <b>English</b> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a>
</p>

<p>
  <a href="https://gitpane.0xbb.me/?lang=en">Website</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#features">Features</a> ·
  <a href="#key-bindings">Key bindings</a> ·
  <a href="#faq">FAQ</a> ·
  <a href="#contributing">Contributing</a>
</p>

<img src="docs/screenshots/en/graph.png" alt="Gitpane's graph view: a lane-based commit graph on the left, commit details with collapsible files on the right" width="900">

</div>

## Highlights

- **Point and click everywhere**: click a file to see its diff, click `+` / `-` to stage, click folders to collapse, scroll through history, click a button to switch branches, right-click for an action menu — and the keyboard is just as fast.
- **A commit graph that's actually readable**: Gitpane lays out the lanes itself — one commit per row, forks and merges joined with rounded lines on the same row, and every branch keeps its color.
- **History by branch**: pick any mix of local and remote branches and the graph shows only those; it keeps loading as you scroll, all the way to the first commit.
- **Collapsible commit details**: one row per file with `+added -removed`; open the ones you care about and see the shape of a large commit at a glance.
- **A companion for AI coding**: refreshes every 2 seconds, so you see what Claude Code or Codex just changed; runs happily as a side panel in a split.
- **Five UI languages**: 简体中文, 繁體中文, English, 日本語 and 한국어 — picked from your system language, or set it yourself.
- **Stays out of the way**: never holds git locks, never blocks on a password prompt, and only needs the `git` already on your system (2.26 or later).

## Quick start

**macOS** · Homebrew

```bash
brew tap 0xBB2B/gitpane https://github.com/0xBB2B/gitpane
brew install 0xBB2B/gitpane/gitpane
```

**Windows** · Scoop

```powershell
scoop bucket add gitpane https://github.com/0xBB2B/gitpane
scoop install gitpane
```

**Linux / from source**

```bash
go install github.com/0xBB2B/gitpane@latest
```

Or grab an archive for your platform from [Releases](https://github.com/0xBB2B/gitpane/releases).

Then run it inside any Git repository:

```bash
gitpane
```

Press `?` for every key binding, `q` to quit.

## Screenshots

<table>
  <tr>
    <td width="60%"><img src="docs/screenshots/en/changes.png" alt="Changes view: folder tree and diff"></td>
    <td width="40%"><img src="docs/screenshots/en/picker.png" alt="View branches picker"></td>
  </tr>
  <tr>
    <td align="center"><sub>Changes: stage / unstage from a folder tree, diff on the right</sub></td>
    <td align="center"><sub>View branches: pick several to see just their history (no checkout)</sub></td>
  </tr>
</table>

## Usage

```bash
gitpane                  # current directory
gitpane ~/code/foo       # a specific directory (any subdirectory of a repo works)
gitpane --lang en        # UI language: zh-CN / zh-TW / en / ja / ko
gitpane --depth 3        # outside a repo, look for repos up to 3 folder levels down (default 2, 0 = off)
gitpane --layout stack   # force the stacked layout; wide forces side by side
gitpane --embed          # panel mode: q doesn't quit, Ctrl+C twice closes (for split-pane setups)
gitpane --version
```

At 100 columns or wider the list and the detail pane sit side by side; narrower terminals get a stacked layout.
Drag the divider between them (in the stacked layout, drag the detail pane's title bar) to resize, or nudge it with `<` `>` and reset with `=`; each tab remembers its own split across restarts.

## Features

- **Files**: browse every file on disk in the worktree as a folder tree (`.gitignore`d ones included and shown dimmed; `.git` is hidden); a folder is read only when you expand it.
  Select a file to see its full content on the right with line numbers; recognized formats such as Go, JavaScript, Python and Markdown get syntax colors, shown as plain text first and colored in place once ready. Binary files are not shown, and files over 1 MB show only the first 1 MB. It refreshes every 2 seconds and keeps your scroll position; right-click to copy the relative / absolute path.
- **Changes**: conflicts / staged / unstaged groups shown as folder trees, each file with `+added -removed` and a status letter.
  Click a file for its diff, click `+` / `-` on the right to stage or unstage, click a folder's `+` to stage the whole folder, and use the buttons on group headers for bulk actions.
  After staging, the cursor moves on to the next file.
- **Diffs**: drawn by Gitpane itself with old and new line numbers, tinted added / removed lines and hunk positions; only the visible part is rendered, so large files stay smooth.
  Long lines wrap by default so nothing is cut off; press `w` to truncate them instead (remembered).
- **Graph**: gitpane opens on the Graph tab. A custom lane layout with one commit per row; forks and merges are joined on the same row with `╭ ╮ ╰ ╯ ├ ┤ ┴ ┼`, and each branch keeps its color.
  The white dot marks HEAD and `○` a merge commit (with a dimmed subject). HEAD, local branches, remote branches and tags are color-coded.
  Scrolling to the bottom loads more, so the entire history is reachable.
- **Switch branches**: on the Graph tab press `b` (or click the orange “⇄ Switch branch” at the bottom) for the switcher; a click runs `git switch`, `/` filters.
  A remote branch gets a local tracking branch of the same name; a branch checked out in another worktree takes you to that worktree; if uncommitted changes conflict, you're told to commit or stash first and nothing is lost.
- **View branches**: all branches are shown by default. Click the blue “All branches ▾” at the top right of the Graph tab to open the picker (the only place to change it),
  select any local or remote branches to see just their history, and click “✕ All” to reset. The picker only chooses what is shown; use `b` to switch branches.
- **Commit details**: the commit message plus one row per file (with `+added -removed`); click a file name to expand or collapse its changes.
  Single-file commits open expanded and multi-file commits start collapsed; `z` or the button in the header toggles them all.
- **Actions**: commit, pull, push (sets `-u origin HEAD` when there's no upstream), fetch, tagging (select a commit in the graph and press `T`; Enter creates and pushes, and push also sends new tags), discard changes (confirmed twice), git init.
- **Right-click menu**: right-click a file to stage / unstage, discard changes (click again in the menu to confirm), or copy its relative / absolute path; right-click a commit to switch to a branch on it or to the commit itself (detached HEAD), add a tag, or copy its hash or message. If your terminal doesn't pass right-clicks through, click “⋯ More” at the bottom or press `m`.
- **git config**: press `C` (or click “C config” in the status bar) to open the config panel. View and edit user name and email (repository-level and global shown separately, with the one in effect marked; saving an empty value removes that level's setting), and add, re-point or remove remotes (removal is confirmed twice and also drops the remote-tracking branches). Outside a repository only the global name and email are shown. If the repository has no remote and the current branch has no upstream, push and pull tell you to press `C` to add one.
- **Languages**: the UI is available in 简体中文, 繁體中文, English, 日本語 and 한국어.
- **Subrepos**: start Gitpane in a folder that isn't a repository (a workspace full of projects, say) and it finds the repositories a few levels down.
  One repo opens straight away; several bring up a picker showing each repo's branch and change count (`/` to filter). Press `o` or click the repo name at the top right to switch at any time.
- **Worktrees**: when you work on several branches in parallel with `git worktree`, a “Worktree: folder ▾” button appears at the top right of the Files and Changes tabs (or press `t`).
  It lists every worktree with its change count; switch to one to view, stage and commit its uncommitted changes. The graph is shared, so its position and filter stay put. Switching from the Files tab keeps you there and opens the same file if the new worktree has it.
- **Select and copy**: drag in any pane to select text; it's copied when you let go. The selection stays within the pane you started in, and code copied from a diff drops the line numbers and `+` / `-`, with wrapped lines joined back together.
- Refreshes every 2 seconds, so changes made by other tools (an AI assistant writing code, say) show up right away.

## Key bindings

| Key | Action |
|---|---|
| `Tab` `1` `2` `3` | Switch between Graph / Changes / Files |
| `j` `k` `↑` `↓` / `g` `G` | Move / jump to top or bottom |
| `Space` | Stage / unstage the current row |
| `Enter` `←` `→` | Collapse / expand folders (`←` on a file jumps to its folder) |
| `z` | Changes: collapse / expand all folders; Graph: expand / collapse all files in commit details |
| `b` | Switch branch with `git switch` (Graph tab; click or Enter to switch, `/` to filter) |
| `o` | Switch between repos found in subfolders (when started outside a repo; `/` to filter, Enter to open) |
| `t` | Switch worktree (git worktree) to see its files and uncommitted changes |
| `c` | Commit (input at the bottom, Enter to confirm, Esc to cancel) |
| `a` / `u` | Stage all / unstage all |
| `x` | Discard changes to the current file (press twice) |
| `p` / `P` / `f` | pull / push / fetch |
| `T` | Tag the selected commit in the graph (suggests the next version, Tab fills it in; Enter creates and pushes) |
| `C` | View / edit git config (user name, email, remotes) |
| `m` | Open the action menu for the selected row (same as right-click) |
| `J` `K` | Scroll the detail pane |
| `w` | Wrap / truncate long lines in the detail pane (remembered) |
| `<` `>` / `=` | Move the divider between list and detail / reset it |
| `r` | Refresh now |
| `?` | Help |
| `q` / `Ctrl+C` | Quit (Ctrl+C twice with `--embed`) |

## Environment variables

| Variable | Description |
|---|---|
| `GITPANE_LANG` | UI language: `zh-CN` / `zh-TW` / `en` / `ja` / `ko` (`--lang` takes precedence) |
| `GITPANE_DEPTH` | Subrepo search depth, default `2`, `0` turns it off (`--depth` takes precedence) |
| `GITPANE_THEME` | `dark` / `light`, for when background detection gets it wrong |
| `GITPANE_NERD_FONT` | Set to `1` to show Nerd Font icons for files, folders and branches |

## FAQ

**How do I copy text from the screen?**
Drag with the mouse to select; it's copied to the clipboard on release (over SSH it goes through your terminal via OSC 52; inside tmux this needs `set -g set-clipboard on`).
You can also hold Shift while dragging (Option in iTerm2, Fn in macOS Terminal) to use your terminal's own selection.

**How do I change the UI language?**
By default Gitpane follows your system language (it checks `LC_ALL`, `LC_MESSAGES` and `LANG`, plus the system settings on macOS and Windows) and falls back to Simplified Chinese when it can't tell.
To pin a language, pass `--lang en` or add `export GITPANE_LANG=en` to your shell profile (Windows: `setx GITPANE_LANG en`).

**How is this different from lazygit or tig?**
Gitpane is lighter: it focuses on the everyday loop — stage, commit, read diffs, browse history — with direct mouse control and a commit graph that's easy to read, so it can live in a side pane all day. For heavy lifting like interactive rebase or cherry-pick, lazygit is still the better tool.

**Will it fight my editor or AI assistant for the git lock?**
No. Gitpane reads status with `GIT_OPTIONAL_LOCKS=0`, so it never takes `index.lock`.

**What if push / pull needs a password?**
Gitpane sets `GIT_TERMINAL_PROMPT=0`, so it reports an error instead of freezing on a prompt. Use an SSH key or a credential helper.

**macOS says the developer can't be verified?**
The Homebrew install takes care of this. For a binary you downloaded yourself, run `xattr -d com.apple.quarantine ./gitpane` once.

**Garbled layout or no mouse on Windows?**
Use [Windows Terminal](https://aka.ms/terminal). The legacy cmd console has incomplete support for mouse input and box-drawing characters.

**Colors look off / I want icons?**
Set `GITPANE_THEME=light|dark` to force a theme. If your terminal uses a Nerd Font, set `GITPANE_NERD_FONT=1` for file icons.

## Project layout

```
main.go                  CLI flags, version info, language selection
docs/                    logo and localized screenshots
.goreleaser.yaml         release config (6 platforms, GitHub Release, Homebrew cask, Scoop)
.github/workflows/
  ci.yml                 push / PR: tests on three OSes + a release dry run
  release.yml            v* tag: the real release
internal/i18n/           i18n: language detection + translation tables (tests catch missing strings)
internal/gitx/           git plumbing (status, numstat, diff, commit, remotes, branches)
  graph.go               lane layout for the commit graph (unit tested)
  discover.go            subrepo discovery (unit tested)
  worktree.go            worktree listing (unit tested)
  files.go               directory listing (marks ignored entries) and file reading (unit tested)
internal/ui/
  model.go / update.go   state, async loading, keyboard and mouse handling
  view.go                layout (stacked / side by side) and rendering; the same layout drives hit-testing
  diffview.go            parsing and drawing of diffs, commit details and graph rows
  render.go              fast styling (bypasses lipgloss.Render for smooth scrolling)
  selection.go           drag-to-select and copy (clipboard / OSC 52)
  picker.go              branch picker
  repos.go               repository picker and switching
  worktree.go            worktree picker and switching
  config.go              git config panel: user name, email, remotes
  split.go               dragging and saving the list / detail divider
  tree.go                changed files → folder tree with guide lines
  files.go               Files tab: folder tree and file content
  theme.go               One Monokai / One Light palettes, icons
```

## Contributing

Issues and pull requests are welcome.

```bash
git clone https://github.com/0xBB2B/gitpane && cd gitpane
go test ./...        # unit tests (graph layout, control-character sanitizing, translation coverage)
go run . ~/some/repo # run it locally
```

Please use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) (`feat:`, `fix:`, `docs:` …) — release notes are generated from them.

**Translations**: UI strings are written in Simplified Chinese in the code and wrapped in `i18n.T("…")`; the other languages live in `internal/i18n/catalog_*.go`.
After adding a string, `go test ./internal/i18n` lists the missing translations. If a translation reads awkwardly, a PR is very welcome.

## Releasing (maintainers)

Releases are automated with GitHub Actions and [GoReleaser](https://goreleaser.com). Pushing a `v*` tag
builds six binaries (macOS / Linux / Windows × amd64 / arm64), creates the GitHub Release,
and commits the Homebrew cask to `Casks/` and the Scoop manifest to `bucket/` on `main`.

This repository doubles as the Homebrew tap and the Scoop bucket, so there's no extra repository to create; the cask and the manifest are pushed to `main` by the release App. The release App is a GitHub App you create yourself, installed only on this repository with only repository contents read/write permission, and it is the only bypass actor of the `main` ruleset.

### Setting up the release App (one time)

1. Create a new App on GitHub: grant only Repository permissions → Contents: Read and write, no webhook (untick Active), and allow it to be installed only on your own account.
2. Install the App on this repository only.
3. Generate a private key and store it as the repository secret `APP_PRIVATE_KEY` (for example `gh secret set APP_PRIVATE_KEY < private-key-file`), then delete the local private key file.
4. Store the App's Client ID as the repository variable `APP_CLIENT_ID` (for example `gh variable set APP_CLIENT_ID --body <Client ID>`).
5. Add the App to the bypass list of the "main 合并前必须通过 CI" ruleset as an exempt actor (Settings → Rules → Rulesets → Bypass list, bypass mode Exempt).

### Notes

- After each release the release App pushes two `chore: …` commits to `main` (one for the Homebrew cask, one for the Scoop manifest); `git pull` before your next push.
- `main` has a ruleset that requires CI to pass, and the only bypass actor is the release App. If the release App is not set up, the release fails before tests and builds, and no Release is created.
- `Casks/` and `bucket/` are generated — don't edit them by hand.

### Cutting a release

```bash
git tag v0.1.0
git push origin v0.1.0
```

Follow the release run on the Actions page. Tags with a suffix such as `-rc` / `-beta` (e.g. `v0.2.0-rc1`)
are marked as pre-releases and are not pushed to brew / scoop.

### Local dry run

```bash
goreleaser check                                       # validate the config
goreleaser release --snapshot --clean --skip=publish   # build everything into dist/ without publishing
```

## Acknowledgements

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) / [Lip Gloss](https://github.com/charmbracelet/lipgloss) / [Bubbles](https://github.com/charmbracelet/bubbles): the TUI framework
- [One Monokai](https://github.com/azemoh/vscode-one-monokai) and [One Light](https://github.com/atom/atom/tree/master/packages/one-light-syntax): color palettes
- [GoReleaser](https://goreleaser.com): cross-platform releases

## License

[MIT](LICENSE) © 0xBB2B
