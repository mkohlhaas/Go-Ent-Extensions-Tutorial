package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	entschema "entgo.io/ent/schema"
	"github.com/ent-extensions-tutorial/ent/mixin"
)

// Comment holds the schema definition for the Comment entity.
type Comment struct {
	ent.Schema
}

func (Comment) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.UUIDMixin{},
		mixin.TimeMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (Comment) Fields() []ent.Field {
	return []ent.Field{
		field.Text("content").
			NotEmpty().
			MaxLen(2000).
			Annotations(SimpleAnnotation{
				"pii": false,
			}),

		field.Bool("edited").
			Default(false).
			Annotations(SimpleAnnotation{
				"internal": true,
			}),
	}
}

func (Comment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("comments").
			Unique().
			Required().
			Comment("Author of the comment"),

		edge.From("post", Post.Type).
			Ref("comments").
			Unique().
			Required().
			Comment("Post this comment belongs to"),

		edge.From("parent", Comment.Type).
			Ref("replies").
			Unique().
			Comment("Parent comment (for threaded replies)"),

		edge.To("replies", Comment.Type).
			Comment("Replies to this comment"),
	}
}

func (Comment) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		SimpleAnnotation{
			"table_prefix": "app_",
			"audit_log":    false,
			"generate_dto": true,
		},
	}
}
