# Queue

Queue is a desktop conference schedule editor with six predefined sessions, a 09:00 start and a waiting area. The editor recalculates start times and total duration after each move.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/12-queue
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/screenshots/queue-commands.png">
  <img src="../../docs/screenshots/queue.png" alt="Queue showing four scheduled sessions and two waiting sessions">
</picture>

## Try the workflow

1. Open **搜索命令** with Cmd+K on macOS or Ctrl+K on Windows and Linux. Type **现场** or **demo**. Press Enter to add the live demo. Use the arrow keys to navigate and Escape to close the panel.
2. Drag a row by its two horizontal bars onto another row, or use its arrows. Select a session by its title. Use Cmd+Up or Cmd+Down on macOS and Ctrl+Up or Ctrl+Down on Windows and Linux to move it.
3. Drop a session in **候场区** or click **移回候场区**. To schedule it again, drag its handle to the [highlighted strip](../../docs/screenshots/queue-drag.png) below the agenda or press **加入**.
4. Choose **撤销** to reverse one change. Choose **保存排程** before closing. The window also supports Cmd+Z and Cmd+S on macOS or Ctrl+Z and Ctrl+S on Windows and Linux.

## Persistence

The first launch starts with four scheduled sessions. Queue saves their ordered IDs as one JSON array below `os.UserConfigDir()` at `TailNative/Queue/schedule.json`. The rest of the catalog appears in the waiting area. The session catalog, durations and start time are fixed in [main.go](main.go). Undo retains up to 32 changes in memory. Closing the window discards unsaved changes without a prompt.

Set `QUEUE_FILE` to use another local file. For an isolated run on macOS or Linux use the following command.

```sh
QUEUE_FILE="$(mktemp -d)/schedule.json" GOWORK=off CGO_ENABLED=0 go run ./examples/12-queue
```

The [local file helper](../internal/localfile/) checks for external changes before saving. If it detects a conflict, note your edits and reopen the file. The helper needs a local filesystem with hard link support for first creation. Invalid JSON, duplicate sessions and unknown IDs fail to load.

## Reuse

The [command palette and shortcut manager](../../docs/commands.md) resolve actions by ID. [DragDrop and SortableList](../../docs/dragdrop.md) share a single release handler. The [template](ui.html) uses matching handler names for row grips and both zones. Run `go test -count=1 ./examples/12-queue` from the root to exercise the workflow with temporary projects.
