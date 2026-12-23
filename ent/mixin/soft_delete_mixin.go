package mixin

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// softDeleteKey is a context key for skipping soft-delete.
type softDeleteKey struct{}

// SkipSoftDelete returns a new context that skips the soft-delete
// interceptor and hook, allowing permanent deletion of records.
//
// Usage:
//
//	ctx := mixin.SkipSoftDelete(ctx)
//	client.User.DeleteOne(u).Exec(ctx) // hard delete, not soft delete
func SkipSoftDelete(parent context.Context) context.Context {
	return context.WithValue(parent, softDeleteKey{}, true)
}

// SoftDeleteMixin adds a deleted_at field for soft deletion pattern.
// Schemas using this mixin will have a "deleted_at" timestamp instead of hard deletes.
type SoftDeleteMixin struct {
	mixin.Schema
}

func (SoftDeleteMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("deleted_at").
			Optional().
			Nillable().
			Comment("Timestamp when the record was soft-deleted. Null means active."),
	}
}

// Interceptors returns interceptors for soft deletion behavior.
// The interceptor runs on the read-path and adds a storage-level
// WHERE deleted_at IS NULL predicate to all queries, ensuring
// soft-deleted records are never returned.
//
// This is auto-registered via ent/runtime (imported in cmd/tutorial/main.go).
func (SoftDeleteMixin) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{
		ent.TraverseFunc(func(ctx context.Context, q ent.Query) error {
			// Skip soft-delete, means include soft-deleted entities.
			if skip, _ := ctx.Value(softDeleteKey{}).(bool); skip {
				return nil
			}
			// Add WHERE deleted_at IS NULL to the query.
			if wp, ok := q.(interface{ WhereP(...func(*sql.Selector)) }); ok {
				wp.WhereP(sql.FieldIsNull("deleted_at"))
			}
			return nil
		}),
	}
}

// Hooks returns hooks for soft deletion behavior.
// The hook runs on the write-path and intercepts Delete/DeleteOne mutations,
// converting them to Update mutations that set deleted_at = now() instead of
// hard-deleting the record.
//
// The concrete mutation types (e.g. *UserMutation) have SetOp(), SetDeletedAt(),
// Client(), and WhereP() methods, but these are NOT on the ent.Mutation interface.
// A type assertion is used to access them. Client() is accessed via reflection
// to avoid importing the generated ent package, which would create a circular
// import (mixin → ent → schema → mixin).
//
// This is auto-registered via ent/runtime (imported in cmd/tutorial/main.go).
func (SoftDeleteMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		ent.Hook(func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				// Skip soft-delete, means delete the entity permanently.
				if skip, _ := ctx.Value(softDeleteKey{}).(bool); skip {
					return next.Mutate(ctx, m)
				}
				if m.Op() != ent.OpDelete && m.Op() != ent.OpDeleteOne {
					return next.Mutate(ctx, m)
				}
				// Type-assert to access SetOp, SetDeletedAt, and WhereP,
				// which are on the concrete mutation types but NOT on
				// the ent.Mutation interface.
				mx, ok := m.(interface {
					SetOp(ent.Op)
					SetDeletedAt(time.Time)
					WhereP(...func(*sql.Selector))
				})
				if !ok {
					return nil, fmt.Errorf("unexpected mutation type %T", m)
				}
				// Add WHERE deleted_at IS NULL to avoid re-soft-deleting
				// an already soft-deleted record.
				mx.WhereP(sql.FieldIsNull("deleted_at"))
				// Convert Delete -> Update.
				mx.SetOp(ent.OpUpdate)
				// Set deleted_at = now().
				mx.SetDeletedAt(time.Now())
				// Re-execute through the client's Mutate method so the
				// mutation is dispatched as an Update (not a Delete).
				// Client() returns *ent.Client which implements ent.Mutator.
				// We use reflection to call Client() to avoid importing the
				// generated ent package (circular import).
				clientVal := reflect.ValueOf(m).MethodByName("Client")
				if !clientVal.IsValid() || clientVal.IsNil() {
					return nil, fmt.Errorf("mutation does not have Client() method")
				}
				client := clientVal.Call(nil)[0].Interface()
				mutator, ok := client.(ent.Mutator)
				if !ok {
					return nil, fmt.Errorf("client does not implement ent.Mutator")
				}
				return mutator.Mutate(ctx, m)
			})
		}),
	}
}

// P adds a storage-level predicate to filter out soft-deleted records.
// Call this on query or mutation builders that support WhereP.
func (SoftDeleteMixin) P(w interface{ WhereP(...func(*sql.Selector)) }) {
	w.WhereP(sql.FieldIsNull("deleted_at"))
}
