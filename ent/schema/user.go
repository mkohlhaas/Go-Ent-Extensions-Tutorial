package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	entschema "entgo.io/ent/schema"
	"github.com/ent-extensions-tutorial/ent/mixin"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Mixin returns the mixins for the User schema.
// This demonstrates composing multiple mixins: UUID + Time + SoftDelete.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.UUIDMixin{},      // UUID primary key
		mixin.TimeMixin{},      // created_at, updated_at
		mixin.SoftDeleteMixin{}, // deleted_at for soft deletion
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").
			Unique().
			NotEmpty().
			Comment("User's email address").
			Annotations(SimpleAnnotation{
				"pii":              true,
				"validation":       "email",
				"graphql_external": true,
			}),

		field.String("name").
			NotEmpty().
			MaxLen(100).
			Comment("User's display name").
			Annotations(SimpleAnnotation{
				"searchable": true,
				"pii":        true,
			}),

		field.String("bio").
			Optional().
			MaxLen(500).
			Comment("User's biography").
			Annotations(SimpleAnnotation{
				"searchable": true,
			}),

		field.Int("age").
			Optional().
			Positive().
			Comment("User's age").
			Annotations(SimpleAnnotation{
				"sensitive": false,
			}),

		field.JSON("metadata", map[string]interface{}{}).
			Optional().
			Comment("Flexible metadata storage").
			Annotations(SimpleAnnotation{
				"internal": true,
			}),

		field.Enum("status").
			Values("active", "inactive", "banned", "pending").
			Default("pending").
			Comment("Account status").
			Annotations(SimpleAnnotation{
				"filterable": true,
			}),

		field.String("external_id").
			Optional().
			Unique().
			Comment("External system identifier").
			Annotations(SimpleAnnotation{
				"generate_helper": true,
			}),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type).
			Comment("Posts authored by this user").
			Annotations(SimpleAnnotation{
				"cascade_delete": true,
			}),

		edge.To("comments", Comment.Type).
			Comment("Comments made by this user"),

		edge.From("followers", User.Type).
			Ref("following").
			Comment("Users who follow this user").
			Annotations(SimpleAnnotation{
				"symmetric": false,
			}),

		edge.To("following", User.Type).
			Comment("Users this user follows"),
	}
}

// Annotations of the User schema.
func (User) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		SimpleAnnotation{
			"table_prefix":   "app_",
			"audit_log":      true,
			"graphql_type":   "UserType",
			"generate_dto":   true,
			"multi_tenant":   true,
		},
	}
}
