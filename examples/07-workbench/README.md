# Workbench

A desktop example combining a [searchable tree and tabs](../../docs/navigation.md) with a local plain-text editor. The catalog contains 13 editable documents in three groups. It is fixed in [documents.go](documents.go). No files are created on launch.

```sh
CGO_ENABLED=0 go run ./examples/07-workbench
CGO_ENABLED=0 go run ./examples/07-workbench --dark
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/screenshots/workbench-dark.png">
  <img src="../../docs/screenshots/workbench-light.png" alt="A searchable outline and three open document tabs in the macOS app">
</picture>

## Try the workflow

1. Edit **项目简报** and switch to **会议纪要**. Make a second edit and switch back. Each tab keeps an independent draft. A dot marks unsaved changes.
2. Close one of those tabs. The [close prompt](../../docs/screenshots/workbench-drafts.png) offers **取消** to keep working, **放弃修改** to discard that draft, or **保存并关闭** to write it before closing. Save errors keep the draft open.
3. Use **+** or **−** to expand or collapse a branch. Click a title to open it, including branch titles. Search for **访谈** to show the matching document with its ancestors. **清空** restores the previous expansion state. **定位目录** clears the query and reveals the active document.
4. Use **展开** to see every branch and the page controls. The tree shows up to ten rows at once. Open five documents to see the four-tab strip and its navigation buttons. Outside text entry, **J/K** move down and up the visible tree, and **H/L** move through open tabs.
5. Press **保存** and relaunch. Saved edits are loaded from disk. **Save drafts before quitting the application.** The close prompt applies to individual tabs. Window close and process exit do not persist drafts or the set of open tabs.

## Storage and scope

Files live under `os.UserConfigDir()/TailNative/Workbench`. Each document has its own UTF-8 file named after a built-in ID, such as `brief.md`. Content is edited as plain text. The default folder on macOS is `~/Library/Application Support/TailNative/Workbench`. For a separate test workspace, set `WORKBENCH_DIR` to a trusted local directory.

[Shared file storage](../internal/localfile/localfile.go) compares the last read version before writing and coordinates cooperating writers with an OS file lock. The first save requires a filesystem that supports hard links. Other editors can still race a replacement. If a conflict occurs, copy the draft before discarding it, then reopen the document to read the current disk version. The application does not merge external edits.

The [model](main.go) holds drafts by ID. The [template](ui.html) keys the editor by active document, keeping a document's native editor separate from the next one. Switching back restores text. OS cursor position, scroll offset and undo history are not persisted.

```sh
go test -count=1 ./treeview ./tabs ./widgets ./mobile ./examples/07-workbench ./examples/internal/...
go test -run '^$' -bench DeepTree10K -benchmem ./treeview
```
