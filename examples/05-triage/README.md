# Triage

Triage is an offline task board for one person on macOS, Windows or Linux. Its desktop window and CLI share the same actions and validation rules. See [Reversible actions and headless tests](../../docs/actions.md) for the Go APIs.

The [UI template](ui.html) uses all five [shared widgets](../../docs/components.md). The app registers their compiler once in [ui.go](ui.go). To try live reload, run `TRIAGE_DEMO=1 CGO_ENABLED=0 go run ./examples/05-triage --watch examples/05-triage/ui.html`.

## Open the desktop app

Run the shell examples from the repository root in Bash or Zsh. Linux requires GTK3, a graphical session and system fonts. Install a font with Chinese glyphs such as Noto Sans CJK for this example. A minimal Xvfb image without fonts can report extreme window dimensions.

```sh
CGO_ENABLED=0 go run ./examples/05-triage demo
```

The demo starts with seven tasks and keeps edits in memory. Run `CGO_ENABLED=0 go run ./examples/05-triage` for a persistent board. Append `--light` or `--dark` to that command to force an appearance. To try a theme with demo data, run `TRIAGE_DEMO=1 CGO_ENABLED=0 go run ./examples/05-triage --dark`.

1. Choose **新建任务** to create a task or **编辑** to open an existing one. Fill in the title, status, priority and notes. Click **创建任务** or **保存修改** to save.
2. Search titles and notes with **搜索**, filter by status or sort by priority. Selections carry across pages. A new search or status filter clears them.
3. Mark tasks and choose **批量完成** to review completion changes. **删除** previews a deletion. **导入计划** opens a JSON plan in the same review screen. Use **上一条** and **下一条** to compare each affected task side by side. Several operations on one task can produce a single change. Choose **确认应用** to commit the whole batch or **取消** to leave the board unchanged.
4. Use **撤销** and **重做** to undo and redo an entire batch in one step. The window keeps up to 32 undo steps for the current session. Each successful undo or redo saves the restored board.

Save your edits before quitting. Drafts and undo history belong to the current window.

![Side-by-side review of a status change on macOS](../../docs/screenshots/triage-review.png)

## Try a plan on a temporary board

```sh
work=$(mktemp -d)
CGO_ENABLED=0 go build -o "$work/triage" ./examples/05-triage
export TRIAGE_FILE="$work/board.json"
"$work/triage" sample > "$work/plan.json"
"$work/triage" preview < "$work/plan.json" > "$work/review.json"
cat "$work/review.json"
```

`sample` prints a plan of seven additions. `preview` reads the plan from standard input and shows the full board before and after the proposed changes. Check both snapshots, then apply the reviewed result.

```sh
"$work/triage" apply --review "$work/review.json" < "$work/plan.json"
"$work/triage" list
```

**Prefer `apply --review`.** Keep the original preview output, including its formatting. Triage checks that the current board matches `before` and the proposed result matches `after`, including IDs and order. If either changed, preview again and inspect the new result. A successful apply reports `"applied": true`. `list` shows `nextId` and `items`.

Only `apply` writes the board from the CLI. Direct `apply < plan.json` runs against the current board without checking a saved review. Each direct application of the sample adds seven more tasks. Setting `TRIAGE_DEMO=1` blocks both forms of `apply`.

Save the following plan as `$work/move.json`. Run `"$work/triage" preview < "$work/move.json"` to see task 2 move to `doing` and a new task appear. Run `unset TRIAGE_FILE` when you finish with the temporary board.

```json
[
  {"name": "move", "args": {"id": 2, "status": "doing"}},
  {"name": "add", "args": {"title": "Review release notes", "priority": "high"}}
]
```

## Plan format

A plan is a UTF-8 JSON array of 1–500 operations, up to 1 MiB total. Each object has exactly `name` and `args`. Operations run in order. A validation error rejects the whole batch. Unknown fields, duplicate keys and `null` values are invalid.

| `name` | Required `args` | Behavior |
| --- | --- | --- |
| `add` | `title` | Assigns the next ID. Omit `id` or use `0`. Optional `notes`, `status` and `priority` default to empty text, `inbox` and `normal`. |
| `edit` | `id`, `title`, `notes`, `status`, `priority` | Replaces all fields of an existing task. |
| `move` | `id`, `status` | Changes only the status. |
| `remove` | `id` | Deletes the task. |

Use positive integer IDs from `list`. Status is `inbox`, `doing` or `done`. Priority is `high`, `normal` or `low`. Titles must be nonblank single lines of up to 120 Unicode code points with no tabs. Notes can span lines and contain up to 8,000 code points.

## Storage and conflicts

The default file is `TailNative/Triage/board.json` under the OS user configuration directory. `TRIAGE_FILE` selects a different path for both interfaces. A missing file starts an empty board. An empty or malformed file stops loading. Preserve the original and restore a known good version before trying again.

Use a trusted local disk with hard link support. Triage rejects a symbolic link in place of the board file. Keep the plan and review in separate files. Leave `.<filename>.lock` in place. The OS releases the lock when the save finishes or the writer exits. Avoid simultaneous edits with external tools that ignore the lock.

A busy lock or a change since the last read blocks saving. Wait for other writers to finish.

- **Desktop** — If you have unsaved edits, choose **复制草稿** and paste the text somewhere safe. Cancel any open review, then choose **重新加载**. This clears undo history. Compare your draft with the current task and reapply the edits you still need.
- **CLI** — Inspect `list`, adjust the plan, then generate and check a fresh preview before retrying.

## Build a local macOS app

On macOS with ImageMagick available, run the following from the repository root. The bundler replaces the specified output directory and signs the local app with an ad hoc signature. Omit the `magick` command and `-icon` option to build without a custom icon.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/triage ./examples/05-triage
magick -background none examples/05-triage/icon.svg PNG32:dist/Triage.png
go run ./cmd/tailnative-bundle -bin dist/triage -name Triage -id dev.tailnative.triage -out dist/Triage.app -icon dist/Triage.png
```
