# contributing

- open an issue before a large change, small fixes can go straight to a pull request.
- write lowercase prose in commits, docs and ui text, and keep the existing style.
- run `go test ./...` and `cd frontend && npm run test:preview` before pushing.
- never add network calls to the release binary, and never weaken the guard.
- stage explicit paths, not `git add .`.
