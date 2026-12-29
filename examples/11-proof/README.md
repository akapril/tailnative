# Proof

Proof is a local magazine cover editor for desktop. It opens a collection of nine sample covers across three sections. A single Go model holds all drafts while the native controls switch between editing, split and preview modes.

Run from the repository root.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/11-proof
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/screenshots/proof-dark.png">
  <img src="../../docs/screenshots/proof.png" alt="Proof editing a cover beside its live preview">
</picture>

## Try it

1. Edit **主标题** and watch the cover change. Each field takes one line. The title, introduction and byline allow 12, 42 and 14 Unicode code points respectively.
2. Open **灯塔手记**, edit its title and use the breadcrumb **蓝色海岸**. Return to **潮汐档案** to see your first edit. Collapse the sidebar to navigate by number.
3. Drag the divider. The **−**, **＋** and **复位** buttons adjust or reset the editor width. Try **预览**, **编辑** and **分栏**. Drafts survive all three views.
4. Choose **保存全部** before closing. Reopen Proof to restore the drafts, selection, sidebar state and preferred editor width. Each launch starts in split mode.

[Light appearance](../../docs/screenshots/proof.png) · [Compact sidebar in dark appearance](../../docs/screenshots/proof-dark.png)

## Local files

The example starts in memory. **保存全部** writes the collection to `TailNative/Proof/covers.json` below `os.UserConfigDir()`. Set `PROOF_FILE` to a different path for a separate project. For a disposable run on macOS or Linux, use the following command.

```sh
PROOF_FILE="$(mktemp -d)/covers.json" GOWORK=off CGO_ENABLED=0 go run ./examples/11-proof
```

The collection has a fixed set of entries. Saving requires every draft to be valid, including drafts on other pages. An invalid project fails to open. A changed file blocks the next save and leaves the current edits in memory. Copy those edits before reopening. Closing the window discards unsaved edits without prompting. The [file helper](../internal/localfile/) uses a local lock and requires hard link support on first save.

## Reuse the components

- [AppShell and Toolbar](../../docs/shell.md) arrange the window and select one editing mode. The toolbar enables saving when the project changes and all fields are valid.
- [Sidebar and Breadcrumb](../../docs/sidebar.md) share a selected page ID. The [model](main.go) keys drafts by that ID.
- [SplitPane](../../docs/splitpane.md) reports absolute divider positions. The [template](ui.html) keeps the editor and the preview in separate slots.

Run `go test -count=1 ./examples/11-proof` from the root for the [headless workflow](main_test.go). The tests use temporary projects.
