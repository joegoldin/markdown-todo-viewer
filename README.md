> **Disclaimer:** This software is provided "as is", without warranty of any
> kind. It is experimental, untested, non-production-ready code built with the
> assistance of LLMs (large language models). Use at your own risk. The
> author(s) accept no liability for any damage, data loss, or other issues
> arising from its use. See [LICENSE](LICENSE) for details.

# MARKDOWN-TODO-VIEWER(1)

## NAME

markdown-todo-viewer, checklist-view - watch and edit a Markdown checklist in the terminal

## SYNOPSIS

    markdown-todo-viewer tasks.md
    markdown-todo-viewer --print --width 60 tasks.md
    cat tasks.md | markdown-todo-viewer -

## DESCRIPTION

Open a checklist beside the process that is updating it. Wrapped tasks use a hanging indent after the checkbox and optional `#aa` ID. Headings, emphasis, code spans and link labels get light styling; IDs are gray italics. This is a checklist reader, not a full CommonMark renderer. Plain Markdown stays on disk.

The arrow opens on the first checkbox and follows the first in-progress task after an external update. Arrow keys select lines. Click a line (including its wrapped continuation) to move the arrow without changing its checkbox, or scroll with the wheel. Drag selects text, double-click selects a word and triple-click selects a task line across its visible wraps. Press Ctrl-C to copy via the terminal clipboard (OSC 52). No selection mode is needed. Add mode and nano release the mouse to the terminal; Home/End go to the beginning/end. Space cycles the selected task and saves. Shift-Up/Down swaps a task with its previous/next sibling, keeping its descendants and indented notes together. On ordinary text it moves one line. Ctrl-A adds a sibling checkbox with an unused ID: type its label (`#` searches existing task IDs and titles; ↑/↓ chooses a match, Tab or Enter inserts it, Esc dismisses), then Enter or Ctrl-O to save, Ctrl-X to cancel. Ctrl-E opens the whole Markdown document in GNU nano at the selected line. Write out with Ctrl-O and return with Ctrl-X; the viewer applies edits on return. Enter follows the first task reference or local file link on the line; Backspace returns from a file link. Ctrl-X quits preview. Plain letters are not preview shortcuts.

The viewer checks disk every half-second, including after atomic replacements. Saves replace a regular file in the same directory and preserve its mode. If the on-disk text changed since editing began, Ctrl-S keeps the proposed Markdown in a private `.todo-draft-*` sibling rather than overwriting the other writer. This is conflict detection, not file locking. Nix includes GNU nano. For a Go-only install, put GNU nano on PATH to enable full-document editing.

## CHECKLIST HISTORY

Append a `# Title` for each new checklist in the same Markdown file. Earlier lists open collapsed in file order; the newest opens expanded. Each heading has its own completed/total count, including tasks inside subgroups. Only expanded headers get the highlighted background. Select a heading and press Space or Enter, or click its triangle, to toggle it independently. Fold choices survive live reloads without changing the Markdown.

In Ctrl-A, type `# A rest inside` to append a checklist, or `## Shopping` to insert a subgroup at the add position. Use normal task indentation for small groups. Task IDs stay unique across the entire file so old references keep working.

## STDOUT AND PIPING

On a terminal, the viewer uses the alternate screen. Redirect stdout or pass `--print` to render once without colors or terminal status escapes. `-` reads stdin in print mode. `--width N` controls print wrapping. Input must be UTF-8 text, not arbitrary terminal escape sequences. The preview inherits your terminal foreground and background. Task IDs use its gray (bright black), in-progress tasks its cyan, and completed tasks its green. Change the terminal palette to theme the viewer, or set `NO_COLOR=1` for a plain preview.

## REX AND PI

Nix installs a `checklist-view` alias. Pi’s `/todos` can also use `PI_CHECKLIST_VIEWER` pointing to the executable. The viewer needs no Pi session, Rex socket or API key. When run interactively under Rex it reports task counts via OSC 7501 and clears its status on exit. Use `--status=always` to force reports, or `--status=never` to disable them. Print mode never emits OSC.

## INSTALLATION

    nix run github:joegoldin/markdown-todo-viewer -- tasks.md
    go install github.com/joegoldin/markdown-todo-viewer@latest

## TESTS

    go test ./...
    go build -o markdown-todo-viewer .
    python3 tests/terminal.py ./markdown-todo-viewer

## LICENSE

MIT. See [LICENSE](LICENSE).

## Shared task owners

An optional trailing comment tags a task without changing its checkbox or ID:

```markdown
- [/] #ab Test routing. <!-- pi-owner: id=FULL_INTERCOM_ID name=routing rex-block=block:00000000-0000-0000-0000-000000000000 -->
```

Click `π – routing`, or select the task and press Tab then Enter. The Pi integration resolves the full Intercom ID on demand; the recorded pane is only a hint. `/todos back` in the visited pane returns to the preview. Outside Rex, owners remain readable labels. Use `## Handoff notes` and one bullet per lasting decision; the section starts folded and shows a note count instead of task progress.
