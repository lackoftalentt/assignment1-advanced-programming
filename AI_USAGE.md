# AI Usage

**Student:** Balykbayev Beibarys  
**Group:** SE-2516

## Tools Used

- **AI Coding Assistant (Gemini / Antigravity)**

## How It Was Used

- Discussed Go package layout (`library`, `shapes`, `company`, `bank`) and how to share a single `bufio.Scanner` across the top-level menu in `main.go` and sub-package menus without losing buffered stdin lines.
- Brainstormed edge cases to validate in `library` (empty fields, duplicate IDs, borrow/return state checks), `shapes` (degenerate triangles in Heron's formula), `company` (nil `Employee` and duplicate `uint64` IDs), and `bank` (non-positive amounts, overdrafts, and `NaN`/`Inf` floats).
- Reviewed unit tests (`*_test.go`), `gofmt` formatting, and `go vet ./...` output.

All files, methods, tests, and explanations in `DECISIONS.md` were reviewed, executed, and verified locally.
