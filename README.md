<div align="center">

# tk

**A terminal-first task manager where the filesystem is the database.**

*Folders are categories. `PRJ_` folders are projects. Tasks are markdown files.*

</div>

Successor to the original `tk`. Tasks are plain `.md` files with YAML
frontmatter — readable in the CLI, Obsidian, nvim, any editor. No database, no
sync, no daemon. Where a task *lives* is its category/project; what changes day
to day (status, due) is its frontmatter. Move a file by hand and nothing
desyncs.

- **Zero-decision capture** — `tk add "thing"` drops it in `inbox/`. Triage later.
- **Folders = organization** — categories are top-level dirs, projects are
  `PRJ_*` dirs. Create them freely; `cd` in and dump notes/assets beside the work.
- **Tiny status set** — `todo → next → now`; `backlog` parks work outside planning.
- **Focus mode** — `tk focus` scopes the dashboard to a few categories/projects
  for the morning; auto-resets at end of day (or after `--for 3h`).
- **fzf everywhere** — `tk pick` is a looping picker; every selection is fuzzy.
- **Dashboard** — bare `tk` shows focus, goals, due-soon, now, next, counts.
- **Agent-friendly** — `--json` on list commands; an `AGENTS.md` anchors the tree.

---

## Install

Requires Go 1.23+ and [fzf](https://github.com/junegunn/fzf).

```sh
cd tk2
make install      # build + install to GOBIN (replaces your existing tk)
tk init           # scaffold the tree + write a sample config
```

`make install` installs into your `GOBIN` (e.g. `~/go/bin`) — the same place an
existing `tk` usually lives — and **backs up the old binary to `tk.old`** first.
So you can revert cleanly:

```sh
make uninstall    # remove the new tk and restore the backed-up old one
make reinstall    # rebuild + reinstall (keeps the original backup)
make install PREFIX=~/.local/bin   # or install somewhere else
```

## The `cd` shim (important)

A binary can't change its parent shell's directory, so `tk cd` *prints* a path
and a shell wrapper does the `cd`. Add to your shell config:

**fish** (`~/.config/fish/functions/tk.fish`):

```fish
function tk
    switch "$argv[1]"
        case cd
            set -l dest (command tk $argv); test -n "$dest"; and cd "$dest"
        case '*'
            command tk $argv
    end
end
```

**bash/zsh**:

```bash
tk() {
  if [ "$1" = cd ]; then
    local d; d="$(command tk "$@")" && [ -n "$d" ] && cd "$d"
  else
    command tk "$@"
  fi
}
```

Then `tk cd` (project) or `tk cd -c` (category) jumps you in. `cd "$(tk week --cd)"`
jumps into the current week.

## Config

`~/.config/tk/config.toml`:

```toml
root   = "~/notes/tk"
editor = "nvim"

[dashboard]
due_soon_days = 3
max_now       = 5
max_next      = 5

[focus]
default_timeout = "0"      # "0" = reset end of day; or "3h", "90m"

[weeks]
enabled = true

[sync]
symlink_agents = true       # AGENTS.md symlinked into categories/projects
archive_by     = "month"    # month | quarter | year

[[widget]]                  # optional dashboard widgets
title = "Thoughts"
path  = "~/notes/thoughts"
pick  = 5                   # show 5 random note titles
```

## Layout

```
<root>/
  AGENTS.md                       root rules (CLAUDE.md → symlink)
  goals.yaml
  inbox/                          capture lands here
    fix-auth-loop.kzf.md
  work/                           any top-level dir = a category
    write-spec.p7q.md
    research.md                   non-task files are left alone
    PRJ_api-rewrite/              PRJ_ dir = a project
      _index.md                   project status + notes
      build-endpoint.a1c.md
  weeks/2026-W25/2026-06-15-Mon.md
  archive/2026-06/work/...        done/shelved, mirrors the tree
```

## Commands

```sh
tk                       dashboard (focus-scoped)
tk add "title"           capture to inbox   (-c/-p fzf into category/project)
tk add "x" --now|--next --due 5 --tags api,bug

tk now|next|todo [id…]   set status (no id → fzf multi-select)
tk backlog [id…]         park ids; no id → fzf backlog → todo/next/now
tk arc [id…]             archive = done/cancel/shelve

tk list                  active tasks  (--status --cat --proj --inbox --due --json)
tk search "q"            title + body search
tk show <id>             print a task file
tk edit [id]             open in $EDITOR

tk pick                  looping fzf picker w/ inline actions
tk plan                  multi-select todo/next → now (backlog excluded)

tk focus                 scope dashboard to cats/projects (--for 3h | clear | status)
tk cd [-p|-c]            print a project/category path (use the shim)

tk cat [new "Name"]      categories
tk proj [new|edit|status]   projects
tk week [--cd]           this week's daily note
tk goals [edit]          deadlines + progress bars
tk sync                  reconcile ids + AGENTS.md symlinks
tk migrate --from <old>  import from the original tk (--dry-run to preview)
```

## Task format

```markdown
---
id: kzf
title: Build X for the Z release
status: todo          # todo | next | now | backlog
due: 2026-06-25       # optional
tags: [api, auth]     # optional
created: 2026-06-20T10:30:00-07:00
updated: 2026-06-20T10:30:00-07:00
---

Notes, links, checklists. `- [ ]` items drive the [2/5] progress in lists.
```

The `<slug>.<id>.md` filename carries the 3-letter id (unique among active
tasks) — that's how `tk now kzf` finds it, and it marks the file as a task vs a
plain note.

---

> Personal tool. The filesystem is the source of truth — edit files directly and
> run `tk sync` whenever you like.
