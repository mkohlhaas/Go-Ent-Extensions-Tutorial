# Mixins and the Default `id` Field

## Summary

Defining an `id` field in a mixin (e.g. `UUIDMixin`) does **not** clash with Ent's default `id` field. Ent only adds its default auto-incrementing integer `id` when no field named `id` exists on the schema. A field named `id` coming from a mixin replaces the default entirely.

## How Ent decides

In `entc/gen/type.go`, `NewType` does two things:

1. It creates a **placeholder default `id` field** (int, auto-increment) for every non-view type:
   ```go
   typ.ID = &Field{
       Name: "id",
       Type: idType, // defaultIDType (int by default)
       ...
   }
   ```

2. It then iterates over all schema fields (including fields contributed by mixins). If any field is named `id`, it **replaces** `typ.ID` with that user-defined field:
   ```go
   if typ.ID != nil && tf.Name == typ.ID.Name {
       if tf.Optional {
           return nil, errors.New("id field cannot be optional")
       }
       typ.ID = tf // user-defined id replaces the default
   } else {
       typ.Fields = append(typ.Fields, tf)
   }
   ```

So there is never more than one `id` field on an entity.

## Behavior in this repo

`ent/mixin/uuid_mixin.go`:

```go
func (UUIDMixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique().
			Comment("Globally unique identifier"),
	}
}
```

Applied to `User`, `Post`, and `Comment` via `Mixin()`:

```go
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.UUIDMixin{},       // ← provides the `id` field (UUID PK)
		mixin.TimeMixin{},       // created_at, updated_at
		mixin.SoftDeleteMixin{}, // deleted_at
	}
}
```

Result:

| Question | Answer |
|---|---|
| Does Ent add a separate default int `id`? | **No.** The mixin's `id` replaces it. |
| How many `id` columns per table? | **One** — the UUID primary key. |
| Is `id` required to be non-optional? | **Yes.** `UUIDMixin.id` has no `.Optional()`, which satisfies Ent's check ("id field cannot be optional"). |
| What type is the primary key? | `uuid.UUID`, not `int`. |
| Which generated APIs use it? | `User.ID()`, `User.Query().FirstID()`, `User.Query().OnlyID()`, mutation `SetID()` / `ID()`, etc. — all typed as `uuid.UUID`. |

## Key rule

**An `id` field defined anywhere on the schema — directly or via a mixin — wins over Ent's default.** Only when no `id` field is present at all does Ent fall back to its default auto-incrementing integer primary key.

## References

- Ent source: `entgo.io/ent@v0.14.6/entc/gen/type.go`, `NewType` (default `id` creation and user-defined `id` replacement).
- Mixin in this repo: `ent/mixin/uuid_mixin.go`.
- Schemas using it: `ent/schema/user.go`, `ent/schema/post.go`, `ent/schema/comment.go`.
