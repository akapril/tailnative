# Planner

Planner is a desktop example for one local workshop plan. It uses [DatePicker](../../docs/datepicker.md), [ComboBox, AutoComplete and MultiSelect](../../docs/choice.md) and [form validation](../../docs/form.md). All fields update the preview as you edit. The app runs offline and never reserves a room or sends invitations.

## Run

From the repository root, run the following command for a disposable plan.

```sh
export GOWORK=off CGO_ENABLED=0
export PLANNER_FILE="$(mktemp -d)/meeting.json"
go run ./examples/09-planner
```

Run the last command again in the same shell to reopen the saved file. Omit the `PLANNER_FILE` override for normal use.

## Try the workflow

1. In **活动主题**, type `photo` and press Enter to select **摄影分享会**. Replace it with custom text and press Escape. The topic accepts up to 32 Unicode code points on one line.
2. In **活动日期**, use the single arrows for months and the double arrows for years. Choose a date on or after the local day when Planner started.
3. In **活动场地**, click the search field, type `south` and press Enter to select **南窗工作室**. Only an enabled option can set the room. Search aliases come from the sample dataset.
4. In **参与者**, choose one to three people. Select a checked person to free a slot. Paging and filtering keep the selections. Click **完成** to close.
5. Click **保存安排**. Try **清空表单** and save again. The four required fields show errors and the previous plan remains on disk.

Use ↑ and ↓ in a search field to move across enabled suggestions. Enter accepts the active row. Escape closes the list. A calendar has its own navigation buttons.

![Calendar with monthly and yearly navigation](../../docs/screenshots/planner-calendar.png)

![Searching for a room by its English alias](../../docs/screenshots/planner-room.png)

![Highlighting a suggested topic](../../docs/screenshots/planner-topic.png)

![Participant selection at the three-person limit](../../docs/screenshots/planner-people.png)

## Storage

The default file is `TailNative/Planner/meeting.json` under `os.UserConfigDir()`. A missing file starts with sample values. Only **保存安排** writes the draft. Closing the window discards unsaved changes. The file stores an ISO date, the topic text, the room ID and an ordered array of participant IDs. An expired date requires a new choice on reopening. Other valid fields remain available.

Use a local directory that supports hard links on first save. The [file helper](../internal/localfile/) coordinates writers with a sibling lock file and checks for changes since opening. If a save conflicts, the draft stays in memory. Copy your changes before reopening the current file. A malformed plan stops startup and leaves the file intact.

## Code and tests

The [template](ui.html) binds the fields to [four Go models](main.go). The app opens one panel at a time and registers just the widgets it needs. [Headless tests](main_test.go) cover leap days, keyboard selection, draft validation, file conflicts and reopening.

```sh
go test -count=1 ./choice ./datepicker ./widgets ./examples/09-planner
go run ./cmd/tailnative-check examples/09-planner
```
