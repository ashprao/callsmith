---
description: "Scaffold a new internal package for Callsmith with correct structure, interfaces, and conventions"
name: "New Package"
argument-hint: "Package name (e.g. transport, persistence, auth)"
agent: "agent"
tools: [read, edit, search]
---

You are scaffolding a new `internal/<package>` package for the Callsmith Go + Fyne desktop app.

Before generating anything, read [.github/copilot-instructions.md](../copilot-instructions.md) and [docs/SPEC.md](../../docs/SPEC.md) so you understand the layer rules, naming conventions, and which types belong where.

## What to scaffold

Given the package name `$ARGUMENTS`, create the directory `internal/$ARGUMENTS/` and populate it according to the rules below.

### Rules

1. **Layer boundary check first.** Identify which layer this package sits in (UI, Application, Auth, AWS, Transport, Persistence, Diagnostics). Do not import from a higher layer. If the package would violate a boundary, stop and explain why.

2. **Every file that defines a persisted struct must include a `Version int` field.** Set the default to `1`. Example:
   ```go
   type Config struct {
       Version int `json:"version"`
       // ... fields
   }
   ```

3. **Error handling.** Every exported function that can fail must return `error` as its last return value. No log-and-swallow patterns — propagate errors to the caller.

4. **No global state.** Do not declare any package-level `var` that is mutated after init, and do not use `init()` functions that set state. Accept dependencies as constructor arguments.

5. **Interfaces go in the package that defines the contract, not the package that implements it.** If this package provides an interface (e.g. `AuthProvider`), define it here. If it implements an interface defined elsewhere, implement it here but do not redefine the interface.

6. **One file per logical concern.** Do not put everything in a single file. Suggested split:
   - `<package>.go` — exported types and constructor
   - One additional file per major sub-concern

7. **Package comment.** Add a `// Package <name> ...` comment to each file's package declaration.

### Do not generate

- Test files (the user will add those separately)
- Placeholder `TODO` comments for features not in the MVP scope — check [docs/SPEC.md §5](../../docs/SPEC.md#5-non-goals-for-mvp) before adding anything extra
- `main.go` or top-level changes (the user will wire dependencies manually)

## Output

For each file you create, show the full file path and the complete file content. After all files, summarise:
- Which layer this package belongs to
- What it imports (and confirm no upward-layer imports)
- What the caller in `main.go` or the Application Layer needs to do to wire it in
