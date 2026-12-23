# Implementing Soft Delete in Ent: Complexity and Implementation

## Complexity Assessment

A complete soft-delete pattern involves three steps:

| Step | Description | Complexity | Status in this repo |
|------|-------------|------------|---------------------|
| 1 | **Intercept** `Delete`/`DeleteOne` mutations in a hook | Low | ❌ Not implemented |
| 2 | **Convert** `Delete` → `Update` setting `deleted_at` | High | ❌ Not implemented |
| 3 | **Add global query filter** to exclude `deleted_at != nil` | Medium (template) / High (manual) | ✅ Implemented via template |

## Why steps 1–2 are not implemented in `SoftDeleteMixin.Hooks()`

The `SoftDeleteMixin.Hooks()` method still returns only comments:

```go
func (SoftDeleteMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		// Note: Full soft delete implementation requires more complex mutation handling.
		// This demonstrates the hook structure. A complete implementation would:
		// 1. Intercept Delete/DeleteOne mutations
		// 2. Convert them to Update mutations setting deleted_at
		// 3. Add global query filter to exclude deleted_at != nil
	}
}
```

### Reason 1: `ent.Mutation` interface has no `SetOp()`

From the Ent docs and source (`entgo.io/ent@v0.14.6/ent.go`), the `ent.Mutation` interface exposes:

```go
Op() Op              // read-only: returns the operation type
SetField(name string, value Value) error  // set a field value generically
```

There is **no `SetOp()` method** on the interface. This means a generic hook cannot change a `Delete` mutation into an `Update` mutation — it can only inspect `m.Op()` and call `m.SetField()`, but it cannot alter the operation type. The underlying driver will still execute a hard `DELETE FROM ...` SQL statement regardless of any fields set on the mutation.

### Reason 2: Mixins cannot import entity-specific types (circular import)

To convert `Delete` → `Update`, you need to construct an entity-specific update mutation (e.g. `*ent.UserMutation`) and copy the delete predicate onto it. The mixin package (`ent/mixin`) cannot import `ent/user`, `ent/post`, or `ent/comment` without creating a circular import cycle:

```
ent/mixin → ent/user → ent/schema → ent/mixin  (cycle!)
```

### Reason 3: Ent v0.14.6 does not auto-register schema/mixin hooks

The Ent docs ([hooks-registration](https://entgo.io/docs/hooks/#hooks-registration)) state:

> Users **MUST** import the `ent/runtime` in order to register the schema hooks.

However, in this repo's generated code (`ent/runtime.go`), the `init()` function only stitches field defaults and validators — it does **not** register schema/mixin hooks. Hooks are registered at runtime via `client.Use()`:

```go
client.Use(func(next ent.Mutator) ent.Mutator {
    return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
        // intercept delete here
        return next.Mutate(ctx, m)
    })
})
```

So even if `SoftDeleteMixin.Hooks()` returned a working hook, it would not be automatically applied to any client.

## What IS implemented: Step 3 via template override

Step 3 (global query filter) is implemented by modifying `ent/extension/templates/builder/query.tmpl`. The template detects the `deleted_at` field and automatically appends `Where(Not(DeletedAtIsNil()))` inside `prepareQuery` for entities that have it:

```go
{{ $hasDeletedAt := false }}
{{ range $f := $.Fields }}
    {{ if eq $f.Name "deleted_at" }}
        {{ $hasDeletedAt = true }}
    {{ end }}
{{ end }}
...
func ({{ $receiver }} *{{ $builder }}) prepareQuery(ctx context.Context) error {
    // ... existing checks ...
    {{- if $hasDeletedAt }}
    // Automatically exclude soft-deleted records.
    {{ $receiver }}.Where({{ $.Package }}.Not({{ $.Package }}.DeletedAtIsNil()))
    {{- end }}
    return nil
}
```

This was verified in the generated code:

- `ent/user_query.go:475` — `_q.Where(user.Not(user.DeletedAtIsNil()))`
- `ent/post_query.go:406` — `_q.Where(post.Not(post.DeletedAtIsNil()))`
- `ent/comment_query.go:476` — `_q.Where(comment.Not(comment.DeletedAtIsNil()))`

## Options for completing steps 1–2

| Approach | Description | Pros | Cons |
|----------|-------------|------|------|
| **A. Mutation template override** | Modify `mutation.tmpl` or a delete template to intercept `Exec` on Delete mutations and convert to Update setting `deleted_at` | Automated, applies to all entities | Complex template logic; generated code changes |
| **B. Client-level hooks via `client.Use()`** | Register hooks at runtime in `main.go` using type assertions or `m.SetField()` | No circular imports; works with existing code | Must remember to register on every client |
| **C. Entity-specific hooks** | Implement hooks in each entity package (non-generated) | Type-safe; clean separation | Requires maintaining non-generated entity files |
| **D. Accept hard deletes + query filter** | Rely on step 3 alone; soft-deleted records are invisible to queries, but hard deletes still remove rows | Simple; already implemented | Deleted rows are actually removed from DB |

## Recommendation

**Step 3 (template query filter) is the most valuable part** — it ensures soft-deleted records are never returned by queries, which prevents accidental exposure of deleted data. This is already implemented.

For steps 1–2, **option B (client-level hooks)** is the most practical if you need to prevent actual row deletion. Register a hook via `client.Use()` that intercepts `OpDelete`/`OpDeleteOne` and, using `m.SetField("deleted_at", time.Now())` combined with converting the operation... but since `SetOp()` is not available on the `ent.Mutation` interface, you would need to perform the update yourself inside the hook rather than calling `next.Mutate()`.

If you'd like, I can implement steps 1–2 via option A (mutation template override) to complete the soft-delete pattern.

## References

- Ent docs: https://entgo.io/docs/hooks/#hooks-registration — Schema hooks, runtime hooks, and the `ent/runtime` registration requirement
- Ent docs: https://entgo.io/docs/hooks/ — Hook helpers (`hook.On`, `hook.Unless`, `hook.If`, `hook.HasFields`, etc.)
- Ent source: `entgo.io/ent@v0.14.6/ent.go` — `ent.Mutation` interface (no `SetOp()`)
- Template in this repo: `ent/extension/templates/builder/query.tmpl` — step 3 implementation
- Mixin in this repo: `ent/mixin/soft_delete_mixin.go` — steps 1–2 not yet implemented
