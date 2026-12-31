# TODO

## Done
- [x] Remove committed binary (`cicd-demo`) and ignore build outputs
- [x] Fix broken `Fibonacci` (infinite recursion) and guard negative `Factorial` in `practice.go`
- [x] Add unit tests for `practice.go` (`practice_test.go`)
- [x] Rewrite `cicd.yml` to build/test the Go project instead of Node.js
- [x] Clean up `.gitignore` (was wrapped in stray markdown fences)
- [x] Fix README typos and formatting

## Next
- [ ] Add a real deploy target (e.g. GitHub Pages, Fly.io, or a release artifact)
- [ ] Add code coverage reporting (`go test -coverprofile`) to CI
- [ ] Pin dependency versions / add `go.sum` checks
- [ ] Add end-to-end smoke test that starts the dashboard and curls `/`
- [ ] Consider merging `ci.yml` and `cicd.yml` into one workflow to avoid duplicate runs
