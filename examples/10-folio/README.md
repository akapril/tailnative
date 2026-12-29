# Folio

An offline desktop index with **100,000 synthetic journal issues** and one local reading list. [TreeSelect and Cascader](../../docs/hierarchy.md) filter by category and region. [Pagination](../../docs/pagination.md) selects a block of 250 records. [VirtualList](../../docs/virtuallist.md) reads just the visible rows and a two-row buffer on each side.

![Browsing the journal index](../../docs/screenshots/folio.png)

## Run

From the repository root, use a temporary reading list for a test run.

```sh
export GOWORK=off CGO_ENABLED=0
export FOLIO_FILE="$(mktemp -d)/reading.json"
go run ./examples/10-folio
```

Omit `FOLIO_FILE` for normal use. Run the last command again with the same file to restore the list.

## Try the workflow

1. Open **全部分类**. Use **+** beside **艺术** to expose its children. Choose **设计** or type **摄影** in the category field and press Enter. Choosing the parent includes all its children.
2. In **全部地区**, choose **华东**. Use **返回** to review other branches or choose **上海** to apply the filter. Navigating intermediate branches leaves the committed selection intact.
3. Select **重置**. Jump to page `400` by pressing Enter in **跳至页**. Scroll to the last issue and click its title. The details show `F-100000`.
4. Click **加入书单**, then **我的书单**. Open the app again and click **我的书单** to check the saved issue. Use **移出书单** to remove it.
5. Search by title, category, city or full call number with **检索** or Enter. The reading list respects the same filters.

![Selecting a category](../../docs/screenshots/folio-tree.png)

![Choosing a city](../../docs/screenshots/folio-area.png)

## Data and storage

The [catalog](main.go) generates eight series and six cities deterministically. Filtering scans all IDs and stores the matches. The [template](ui.html) receives only the current page controls, a bounded row window and the selected issue. Changing page or applying a filter starts at the first match.

The default reading list is `TailNative/Folio/reading.json` under `os.UserConfigDir()`. Adding or removing a journal saves its numeric ID immediately. A failed write leaves the previous selection intact. If another window changed the file, reopen it before retrying. The [local file helper](../internal/localfile/) needs a local filesystem supporting hard links for first creation. Malformed lists stop startup and remain untouched.

```sh
go test -count=1 ./examples/10-folio ./treeselect ./cascader ./pagination ./virtuallist ./widgets ./mobile
go run ./cmd/tailnative-check examples/10-folio
```
