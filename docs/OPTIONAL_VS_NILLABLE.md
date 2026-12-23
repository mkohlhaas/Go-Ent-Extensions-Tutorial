# `Optional()` vs `Nillable()` in Ent

## Summary

`Optional()` and `Nillable()` control **different layers**:

- **`Optional()`** — **database** layer. Makes the SQL column nullable (`NULL` allowed).
- **`Nillable()`** — **Go struct** layer. Makes the generated field a pointer (`*T` instead of `T`).

They are complementary: a soft-delete `deleted_at` field needs **both**.

| | `Optional()` | `Nillable()` |
|---|---|---|
| Sets | `desc.Optional = true` | `desc.Nillable = true` |
| Layer | Database column nullability | Generated Go struct field |
| Go type | `time.Time` (value) | `*time.Time` (pointer) |
| SQL column | `deleted_at` allows `NULL` | no direct effect on the column |
| Meaning of `nil`/NULL | Column may store SQL NULL | Go field can be a nil pointer |

## Source confirmation

Ent's own comments in `schema/field/field.go`:

> `Nillable`: Unlike "Optional" only fields, "Nillable" fields are pointers in the generated struct.
> `Optional`: Unlike edges, fields are required by default.

In `entc/gen/type.go`, database column nullability comes from `Optional`:
```go
Nullable: f.Optional,
```

And Go pointer-ness comes from `Nillable`:
```go
func (f Field) NillableValue() bool {
    return f.Nillable && !f.Type.RType.IsPtr()
}
```

## Example: `SoftDeleteMixin`

```go
func (SoftDeleteMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("deleted_at").
			Optional().
			Nillable().
			Comment("Timestamp when the record was soft-deleted. Null means active."),
	}
}
```

Generated field:
```go
DeletedAt *time.Time
```

| Combination | Go field | SQL column | Problem |
|---|---|---|---|
| `Optional()` only | `time.Time` | `NULL` allowed | Can't distinguish "never set" from zero time |
| `Nillable()` only | `*time.Time` | `NOT NULL` | Pointer can be nil but DB rejects NULL |
| **`Optional()` + `Nillable()`** | **`*time.Time`** | **`NULL` allowed** | ✅ `nil` = active, non-nil = deleted at time |

## Decision guide

- Use **`Optional()`** when you want the database column to allow `NULL`.
- Use **`Nillable()`** when you want the generated Go struct field to be a pointer (`*T`) so you can represent "unset" as `nil` in Go.
- For soft-delete timestamps, nullable JSON fields, or any "optional" value where absence matters, use **both**.

## Where to see it in this repo

**Generated struct** — `ent/user.go`, line 28 — the `Nillable()` effect:

```go
// Timestamp when the record was soft-deleted. Null means active.
DeletedAt *time.Time `json:"deleted_at,omitempty"`
```

Compare with the fields from `TimeMixin` (which uses neither option) on lines 24–26:

```go
CreatedAt time.Time `json:"created_at,omitempty"`   // value type, NOT NULL column
UpdatedAt time.Time `json:"updated_at,omitempty"`   // value type, NOT NULL column
DeletedAt *time.Time `json:"deleted_at,omitempty"` // pointer type, NULL column
```

The `*time.Time` pointer (instead of `time.Time`) is the visible result of `Nillable()`.

**Migration schema** — `ent/migrate/schema.go`, line 16 — the `Optional()` effect:

```go
{Name: "deleted_at", Type: field.TypeTime, Nullable: true},
```

`Nullable: true` is the visible result of `Optional()`. The same pattern repeats for the `post` and `comment` tables on lines 54 and 83.

## References

- Ent source: `entgo.io/ent@v0.14.6/schema/field/field.go` — `Optional()` / `Nillable()` builders and their comments.
- Ent source: `entgo.io/ent@v0.14.6/entc/gen/type.go` — `Nullable: f.Optional` (column) and `NillableValue()` (Go pointer).
- Mixin in this repo: `ent/mixin/soft_delete_mixin.go`.

