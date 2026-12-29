# Inbox

An offline desktop inbox for trying [Dialog, Toast, Popover and ContextMenu](../../docs/overlays.md). Five sample letters reset on each launch. The example does not connect to an email account or write to disk.

```sh
CGO_ENABLED=0 go run ./examples/08-inbox
CGO_ENABLED=0 go run ./examples/08-inbox --dark
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/screenshots/inbox-menu.png">
  <img src="../../docs/screenshots/inbox-dialog.png" alt="Confirming an archive operation in the native inbox window">
</picture>

1. Open **筛选** and try [未读来信](../../docs/screenshots/inbox-filter.png). Open a message using its title. Reading status changes only when you choose that action.
2. Right-click the title of a different letter or press **M** for the current letter. In the [menu](../../docs/screenshots/inbox-menu.png), use Up and Down to navigate, Enter to choose and Escape to close. The **更多** button opens the same actions.
3. Choose **归档…**. Check the title in the [dialog](../../docs/screenshots/inbox-dialog.png). Cancel or confirm. Other controls are disabled until you close the dialog.
4. Choose [撤销](../../docs/screenshots/inbox-toast.png) in the notification within six seconds. After it disappears, use **筛选 → 已归档** and **移回** to restore the letter. Pinning is unavailable in the archive.

The [template](ui.html) uses four optional definitions. The [Go handlers](main.go) share the same actions between mouse and keyboard. [Headless tests](main_test.go) exercise selection, confirmation, undo, disabled controls and empty lists.

```sh
go test -count=1 ./overlay ./widgets ./examples/08-inbox ./mobile
```
