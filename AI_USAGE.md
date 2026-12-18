# AI Usage

## Tools Used
- **Codex** (OpenAI)

## Purpose of Use
All core architecture and implementation were written independently. Codex was used strictly for **code review**, **refactoring**, and **debugging**:
- **Debugging:** Helped diagnose compiler/runtime errors (such as pointer vs. value receivers, race conditions, and edge-case error handling).
- **Code Review:** Reviewed code structure, readability, and adherence to Go conventions (`gofmt` and `go vet ./...`), as well as suggested idiomatic improvements.