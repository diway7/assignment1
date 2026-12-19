
---

### `AI_USAGE.md`

```markdown
# AI Usage Disclosure

**Tools used:** Google Gemini

## How AI was used
- **Concept clarification:** Explained Go basics relevant to this assignment, including `map` initialization with `make(map[string]Book)`, pointer vs. value receivers, standard library packages (`fmt`, `bufio`, `errors`, `strings`), and interface usage.
- **Debugging & project setup:** Assisted with resolving module path and import mismatches between `go.mod` and `main.go`, fixing `.gitignore` setup, and structuring Git commands to initialize the repository inside `assignment1/`.
- **Drafting code & documentation:** Helped draft boilerplate implementations for `shapes`, `company`, `bank`, `main.go`, and the templates for `README.md` and `AI_USAGE.md`.

## Verification
Documentation were reviewed, formatted with `gofmt -w .`, checked with `go vet ./...`, and tested interactively via `go run .` to make sure every requirement works and can be explained during the Defence Quiz.
