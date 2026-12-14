package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	entschema "entgo.io/ent/schema"
	"github.com/ent-extensions-tutorial/ent/mixin"
)

// Post holds the schema definition for the Post entity.
type Post struct {
	ent.Schema
}

func (Post) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.UUIDMixin{},
		mixin.TimeMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			NotEmpty().
			MaxLen(200).
			Annotations(SimpleAnnotation{
				"searchable": true,
				"pii":        false,
			}),

		field.Text("content").
			Annotations(SimpleAnnotation{
				"searchable": true,
			}),

		field.Bool("published").
			Default(false).
			Annotations(SimpleAnnotation{
				"filterable": true,
			}),

		field.Time("published_at").
			Optional().
			Nillable().
			Annotations(SimpleAnnotation{
				"sortable": true,
			}),

		field.Int("view_count").
			Default(0).
			Annotations(SimpleAnnotation{
				"internal": true,
			}),

		field.JSON("tags", []string{}).
			Optional().
			Annotations(SimpleAnnotation{
				"searchable": true,
			}),

		field.Enum("visibility").
			Values("public", "private", "unlisted").
			Default("public").
			Annotations(SimpleAnnotation{
				"filterable": true,
			}),
	}
}

func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("posts").
			Unique().
			Required().
			Comment("Author of the post"),

		edge.To("comments", Comment.Type).
			Comment("Comments on this post").
			Annotations(SimpleAnnotation{
				"cascade_delete": true,
			}),
	}
}

func (Post) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		SimpleAnnotation{
			"table_prefix": "app_",
			"audit_log":    true,
			"generate_dto": true,
		},
	}
}
