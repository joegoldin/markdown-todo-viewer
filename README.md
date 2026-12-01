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

The selection opens on an empty line at EOF, without modifying the file. Arrow keys or `j`/`k` select lines; `g`/`G` go to the beginning/end. Space cycles a task through `[ ]`, `[/]`, `[x]` and saves. `e` edits the selected line, `a` adds a line below, Ctrl-S saves, Esc cancels. Enter follows the first task reference or local file link on the line; Backspace returns from a file link. `q` quits preview.

The viewer checks disk every half-second, including after atomic replacements. Saves replace a regular file in the same directory and preserve its mode. If the on-disk text changed since editing began, Ctrl-S keeps the proposed Markdown in a private `.todo-draft-*` sibling rather than overwriting the other writer. This is conflict detection, not file locking. Use a normal editor for bulk or multiline edits.

## STDOUT AND PIPING

On a terminal, the viewer uses the alternate screen. Redirect stdout or pass `--print` to render once without colors or terminal status escapes. `-` reads stdin in print mode. `--width N` controls print wrapping. Input must be UTF-8 text, not arbitrary terminal escape sequences. Set `NO_COLOR=1` for a plain preview.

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
