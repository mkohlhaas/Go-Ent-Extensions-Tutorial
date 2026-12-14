package mixin

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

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

// Hooks returns hooks for soft deletion behavior.
func (SoftDeleteMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		// Note: Full soft delete implementation requires more complex mutation handling.
		// This demonstrates the hook structure. A complete implementation would:
		// 1. Intercept Delete/DeleteOne mutations
		// 2. Convert them to Update mutations setting deleted_at
		// 3. Add global query filter to exclude deleted_at != nil
	}
}
