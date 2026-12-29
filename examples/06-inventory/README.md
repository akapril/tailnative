# Inventory

A desktop example with 10,000 simulated products, ten visible rows per page and a validated editor. Each launch starts with a fresh dataset. Saving updates the current session only.

```sh
CGO_ENABLED=0 go run ./examples/06-inventory
CGO_ENABLED=0 go run ./examples/06-inventory --dark
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/screenshots/inventory-dark.png">
  <img src="../../docs/screenshots/inventory-light.png" alt="Inventory on macOS with a ten-row table and a product editor">
</picture>

## Try it

1. Select a row with its square button. Move to another page and use the square in the header to select the page. The footer shows the number of selected products and the sum of their available units across **all** pages, including hidden rows. **清空选择** clears the selection.
2. Click **在库** twice to sort by stock in descending order. Enter a page number and press Return, or search for `WH-00001`. **只看需补货** keeps products at or below their reorder threshold. **重置** clears both filters.
3. Click **编辑** for `WH-00001`. Set **已预留数量** to `84` while **在库数量** is `83`. Clear the name and click **保存修改**. The editor [shows both errors](../../docs/screenshots/inventory-validation.png) and keeps the previous record. Change the stock to `90` and enter a name. The error clears and the editor previews 6 available units.
4. Try editing a different product while the draft has changes. Save or use **还原** to discard the changes first. Filters, sorting and paging leave the editor attached to its original product. **定位** clears the filters and jumps back to that product.

Outside text entry, **J** moves down, **K** moves up and **X** toggles the active product when it is on the current page. The on-screen actions work independently of these shortcuts.

## Reuse

- [Table model](../../docs/datatable.md) and [form rules](../../docs/form.md) can be imported separately. See [items.go](items.go) for typed comparators, conditional formatting and cross-field validation.
- [main.go](main.go) retains drafts by product ID. [ui.html](ui.html) uses the table's default slot for selected totals and the `navigation` slot for direct page entry.
- The table keeps the entire dataset in memory. Only the current page is formatted and mounted. This desktop layout assumes a content area of at least 1120 × 804 logical units. Use fewer columns and a smaller page on compact screens.
- For real data, persist a validated record before resetting the draft. [Triage](../05-triage/) demonstrates atomic file replacement and conflict handling.

```sh
go test -count=1 ./examples/06-inventory ./datatable ./form ./widgets ./mobile
go test -run '^$' -bench Table10K -benchmem ./datatable
```

The benchmarks time Go operations only. They exclude template evaluation, native layout and drawing.
