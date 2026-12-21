package extension

import (
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema"
)

// AnnotationExtension demonstrates the entc.Extension API.
// It reads annotations from schemas/fields/edges and generates additional code.
type AnnotationExtension struct {
	entc.DefaultExtension
}

// Name returns the extension name.
func (AnnotationExtension) Name() string {
	return "annotation-extension"
}

// Hooks returns the codegen hooks.
func (AnnotationExtension) Hooks() []gen.Hook {
	return []gen.Hook{
		// Hook runs after the graph is built but before templates are executed
		AnnotationExtensionHook,
	}
}

// Annotations returns global annotations.
func (AnnotationExtension) Annotations() []schema.Annotation {
	return nil
}

// Templates returns custom templates.
func (AnnotationExtension) Templates() []*gen.Template {
	return nil
}

// AnnotationExtensionHook processes annotations and adds generated files.
func AnnotationExtensionHook(next gen.Generator) gen.Generator {
	return gen.GenerateFunc(func(g *gen.Graph) error {
		// Process each node (schema) in the graph
		for _, node := range g.Nodes {
			processNodeAnnotations(node)

			// Generate DTO file if annotation says so
			if shouldGenerateDTO(node) {
				if err := generateDTOFile(g, node); err != nil {
					return err
				}
			}

			// Generate audit log triggers if annotation says so
			if shouldAuditLog(node) {
				if err := generateAuditLogSQL(g, node); err != nil {
					return err
				}
			}
		}

		return next.Generate(g)
	})
}

// processNodeAnnotations inspects and logs annotations for demonstration.
func processNodeAnnotations(node *gen.Type) {
	// Schema-level annotations
	if ann := node.Annotations; ann != nil {
		for k, v := range ann {
			// In a real extension, you'd use these to drive code generation
			_ = k
			_ = v
		}
	}

	// Field-level annotations
	for _, field := range node.Fields {
		if ann := field.Annotations; ann != nil {
			for k, v := range ann {
				// Example: "pii": true, "searchable": true, etc.
				_ = k
				_ = v
			}
		}
	}

	// Edge-level annotations
	for _, edge := range node.Edges {
		if ann := edge.Annotations; ann != nil {
			for k, v := range ann {
				// Example: "cascade_delete": true
				_ = k
				_ = v
			}
		}
	}
}

func shouldGenerateDTO(node *gen.Type) bool {
	if ann := node.Annotations; ann != nil {
		if v, ok := ann["generate_dto"]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return false
}

func shouldAuditLog(node *gen.Type) bool {
	if ann := node.Annotations; ann != nil {
		if v, ok := ann["audit_log"]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return false
}

// generateDTOFile generates a DTO (Data Transfer Object) for the node.
// This demonstrates creating entirely new generated files.
// func generateDTOFile(g *gen.Graph, node *gen.Type) error {
func generateDTOFile(_ *gen.Graph, _ *gen.Type) error {
	// In a real implementation, you'd use Go templates to generate the file
	// For this tutorial, we'll just show the concept

	// The generated file would look like:
	// package dto
	//
	// type UserDTO struct {
	//     ID        uuid.UUID `json:"id"`
	//     Email     string    `json:"email"`
	//     Name      string    `json:"name"`
	//     // ... only non-pii fields
	// }

	return nil
}

// generateAuditLogSQL generates SQL triggers for audit logging.
// This demonstrates generating SQL migration files.
// func generateAuditLogSQL(g *gen.Graph, node *gen.Type) error {
func generateAuditLogSQL(_ *gen.Graph, _ *gen.Type) error {
	// Would generate SQL like:
	// CREATE TRIGGER audit_user_insert AFTER INSERT ON app_users...
	// CREATE TRIGGER audit_user_update AFTER UPDATE ON app_users...

	return nil
}

// NewAnnotationExtension creates a new annotation extension.
func NewAnnotationExtension() *AnnotationExtension {
	return &AnnotationExtension{}
}
