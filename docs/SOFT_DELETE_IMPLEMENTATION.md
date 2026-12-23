# Implementing Soft Delete in Ent: Complexity and Implementation

## Complexity Assessment

A complete soft-delete pattern involves three steps:

| Step | Description | Complexity | Notes |
|------|-------------|------------|-------|
| 1 | **Intercept** `Delete`/`DeleteOne` mutations in a hook | Low | Check `m.Op()` in `ent.Hook` |
| 2 | **Convert** `Delete` → `Update` setting `deleted_at` | Medium–High | Mixin hooks receive a type-erased `ent.Mutation`; constructing an entity-specific update mutation (e.g. `*UserMutation`) from a generic mixin requires knowing the concrete type at runtime. Without circular imports, this cannot be done generically from `ent/mixin` — it needs entity-specific code or a template change. |
| 3 | **Add global query filter** to exclude `deleted_at != nil` | High (manual) / Low (template) | Ent v0.14.6 has no built-in global query scope. Every `Query()`, `First()`, `All()`, `Count()` would need `Where(Not(DeletedAtIsNil()))` added manually — easy to forget. A template override automates this. |

### Why step 2 is hard from a mixin

`SoftDeleteMixin.Hooks()` returns `[]ent.Hook`, where `ent.Hook` is `func(ent.Mutator) ent.Mutator`. The mutation passed to the hook is an `ent.Mutation` interface — type-erased. To convert a `Delete` into an `Update`, you need to construct an entity-specific update mutation (e.g. `*UserMutation`) and copy the delete predicate onto it. The mixin package cannot import the generated entity packages (`ent/user`, `ent/post`, …) without creating a circular import cycle (`mixin → user → schema/user → mixin`).

### Why step 3 is the best place for a template change

A template override in `query.tmpl` can detect the `deleted_at` field and automatically append `Where(Not(DeletedAtIsNil()))` to every query for that entity. This is the cleanest, least error-prone approach.

## Recommended Approach

Use **template overrides for step 3** (modify `query.tmpl` to auto-apply the filter on all reads). Steps 1–2 (converting deletes to updates) can be handled by a mutation hook, but the generic mixin cannot construct entity-specific update mutations; the template change for step 3 gives you the most valuable protection — ensuring soft-deleted records are never returned by queries.

## Implementation

### Step 3 — Template change (`query.tmpl`)

In `ent/extension/templates/builder/query.tmpl`, detect the `deleted_at` field and auto-append `Where(Not(DeletedAtIsNil()))` inside `prepareQuery` so every query for entities with soft-delete excludes deleted records:

```go
{{ $hasDeletedAt := false }}
{{ range $f := $.Fields }}
    {{ if eq $f.Name "deleted_at" }}
        {{ $hasDeletedAt = true }}
    {{ end }}
{{ end }}
...
func ({{ $receiver }} *{{ $builder }}) prepareQuery(ctx context.Context) error {
    // ... existing interceptor / path / policy checks ...
    {{ if $hasDeletedAt }}
    // Automatically exclude soft-deleted records.
    {{ $receiver }}.Where({{ $.Package }}.Not({{ $.Package }}.DeletedAtIsNil()))
    {{ end }}
    return nil
}
```

### Steps 1–2 — Mutation hook (`soft_delete_mixin.go`)

The mixin's `Hooks()` can intercept `OpDelete`/`OpDeleteOne`. Full conversion to an `Update` mutation requires entity-specific code (see step 2 complexity above), so the hook demonstrates the interception point:

```go
func (SoftDeleteMixin) Hooks() []ent.Hook {
    return []ent.Hook{
        func(next ent.Mutator) ent.Mutator {
            return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
                if m.Op() == ent.OpDelete || m.Op() == ent.OpDeleteOne {
                    // Intercept delete operations here. Full conversion to
                    // an update setting deleted_at requires entity-specific
                    // mutation construction which is not possible generically
                    // from a mixin without circular imports.
                }
                return next.Mutate(ctx, m)
            })
        },
    }
}
```

## Verification

After making the template change, run `make generate` and confirm that `ent/user_query.go`, `ent/post_query.go`, and `ent/comment_query.go` each contain a `prepareQuery` that adds `Where(Not(...DeletedAtIsNil()))`.

## References

- Ent source: `entgo.io/ent@v0.14.6/ent.go` — `ent.Hook` and `ent.Mutator` definitions.
- Ent source: `entgo.io/ent@v0.14.6/entc/gen/type.go` — `prepareQuery` execution flow.
- Template in this repo: `ent/extension/templates/builder/query.tmpl`.
- Mixin in this repo: `ent/mixin/soft_delete_mixin.go`.
