# Implementing Soft Delete in Ent: Complete Pattern

## Overview

This repo implements the complete soft-delete pattern following Ent's official documentation
(https://entgo.io/docs/interceptors/#soft-delete). The pattern uses **interceptors** for the
read-path and **hooks** for the write-path.

## Three Steps

| Step | Description | Location | Status |
|------|-------------|----------|--------|
| 1 | **Intercept** `Delete`/`DeleteOne` mutations in a hook | `ent/mixin/soft_delete_mixin.go` | ✅ Implemented |
| 2 | **Convert** `Delete` → `Update` setting `deleted_at` | `ent/mixin/soft_delete_mixin.go` | ✅ Implemented |
| 3 | **Add global query filter** to exclude `deleted_at IS NOT NULL` | `ent/extension/templates/builder/query.tmpl` | ✅ Implemented |

## Step 1 & 2 — Hooks (write-path)

`SoftDeleteMixin.Hooks()` intercepts `OpDelete`/`OpDeleteOne` mutations and converts them to
`OpUpdate` mutations that set `deleted_at = time.Now()` instead of hard-deleting the record.

### Key challenge: `ent.Mutation` has no `SetOp()`

The `ent.Mutation` interface exposes `Op()` (read-only) but **no `SetOp()`**. A generic hook
cannot change a `Delete` mutation into an `Update` mutation through the interface alone.

### Solution: Type assertion + reflection

The hook uses a type assertion to access `SetOp()`, `SetDeletedAt()`, and `WhereP()` on the
concrete mutation type (e.g. `*UserMutation`), which DOES have these methods. `Client()` is
accessed via reflection to avoid importing the generated `ent` package (which would create a
circular import: `mixin → ent → schema → mixin`).

```go
mx, ok := m.(interface {
    SetOp(ent.Op)
    SetDeletedAt(time.Time)
    WhereP(...func(*sql.Selector))
})
mx.WhereP(sql.FieldIsNull("deleted_at"))
mx.SetOp(ent.OpUpdate)
mx.SetDeletedAt(time.Now())

// Re-execute through client.Mutate so it's dispatched as an Update
clientVal := reflect.ValueOf(m).MethodByName("Client")
mutator := clientVal.Call(nil)[0].Interface().(ent.Mutator)
return mutator.Mutate(ctx, m)
```

## Step 3 — Template override (read-path)

`ent/extension/templates/builder/query.tmpl` detects entities with a `deleted_at` field and
automatically appends `Where(DeletedAtIsNil())` inside `prepareQuery`. This ensures every
query for a soft-delete entity excludes soft-deleted records by default:

```go
{{ $hasDeletedAt := false }}
{{ range $f := $.Fields }}
    {{ if eq $f.Name "deleted_at" }}
        {{ $hasDeletedAt = true }}
    {{ end }}
{{ end }}

func ({{ $receiver }} *{{ $builder }}) prepareQuery(ctx context.Context) error {
    // ... existing checks ...
    {{- if $hasDeletedAt }}
    // Automatically exclude soft-deleted records (deleted_at IS NULL).
    {{ $receiver }}.Where({{ $.Package }}.DeletedAtIsNil())
    {{- end }}
    return nil
}
```

## Step 3 — Interceptor (alternative read-path filter)

`SoftDeleteMixin.Interceptors()` returns an `ent.TraverseFunc` that adds
`WhereP(sql.FieldIsNull("deleted_at"))` to all queries. This is auto-registered via
`ent/runtime` (imported in `cmd/tutorial/main.go`). It's an alternative to the template
approach — both can coexist (the filter is idempotent).

## Skip mechanism

`SkipSoftDelete(ctx)` returns a context that bypasses both the interceptor and hook,
allowing permanent deletion when needed:

```go
ctx := mixin.SkipSoftDelete(ctx)
client.User.DeleteOne(u).Exec(ctx) // hard delete, not soft delete
```

## Auto-registration

Mixin hooks and interceptors are auto-registered at runtime via `ent/runtime/runtime.go`'s
`init()` function, which reads `user.Hooks[0]` and `user.Interceptors[0]` from the mixin.
`cmd/tutorial/main.go` imports `_ "ent-extensions-tutorial/ent/runtime"` to trigger this.

Note: `cmd/generate/main.go` passes feature flags (`intercept`, `entql`, etc.) to
`entc.Generate()` to ensure the runtime init function and field defaults are generated.

## Files changed

| File | Change |
|------|--------|
| `ent/mixin/soft_delete_mixin.go` | Full `Fields()`, `Interceptors()`, `Hooks()`, `SkipSoftDelete()`, `P()` |
| `ent/extension/templates/builder/query.tmpl` | Auto-add `DeletedAtIsNil()` in `prepareQuery`; fix `Active()` logic; make `WithSoftDelete()` no-op; skip nil interceptors |
| `cmd/generate/main.go` | Pass feature flags to `entc.Generate()` |
| `cmd/tutorial/main.go` | Import `ent/runtime` for auto-registration |
| `.gitignore` | Ignore `ent/intercept/` and `ent/*ql.go` generated files |

## References

- Ent docs: https://entgo.io/docs/interceptors/#soft-delete — Complete soft-delete pattern
- Ent docs: https://entgo.io/docs/hooks/#hooks-registration — Schema hooks and runtime registration
- Ent source: `entgo.io/ent@v0.14.6/ent.go` — `ent.Mutation`, `ent.Hook`, `ent.Interceptor`, `ent.Traverser`
- Mixin: `ent/mixin/soft_delete_mixin.go`
- Template: `ent/extension/templates/builder/query.tmpl`
