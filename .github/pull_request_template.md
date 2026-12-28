## Summary

<!-- What does this PR change and why? -->

## Type of change

- [ ] Bug fix
- [ ] New feature
- [ ] Documentation
- [ ] Refactor / tests / CI
- [ ] Release / packaging

## Related issues

<!-- Fixes #... -->

## How has this been tested?

- [ ] `go test ./...`
- [ ] `go vet ./...`
- [ ] `make race`
- [ ] `pnpm --dir frontend build` (and committed `frontend/dist` is updated)
- [ ] Platform package cross-compile checks (see CONTRIBUTING.md)
- [ ] Manual GUI smoke test with a throwaway `--data-dir`

Platforms tested:

- OS / version:
- Desktop / session:
- Collector mode and whether elevated:

## Screenshots / recordings

<!-- For UI changes, before/after images are very helpful. -->

## Checklist

- [ ] Code follows the project's architecture and layering rules (core packages stay UI-independent; RPC goes through `src/lib/api.ts`; bindings/dist regenerated if needed).
- [ ] UI changes follow the monochrome design system in `docs/DESIGN.md`.
- [ ] Core packages remain UI-independent (`collector`, `service`, `store`, `report`, `config`).
- [ ] Tests were added or updated for logic changes.
- [ ] eBPF generated files were regenerated and committed if `traffic.bpf.c` changed.
- [ ] Docs (README / docs/FEATURES.md / docs/ARCHITECTURE.md / AGENTS.md) and CHANGELOG were updated when needed.
- [ ] No secrets, tokens, or private usage data are included.
- [ ] Limited/fallback collector modes still report honestly.
