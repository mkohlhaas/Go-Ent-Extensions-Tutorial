package extension

import (
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema"
	"fmt"
)

// GraphExtension demonstrates modifying the Ent graph during codegen.
// It can add fields, edges, indexes, or even entire nodes programmatically.
type GraphExtension struct {
	entc.DefaultExtension
}

func (GraphExtension) Name() string {
	return "graph-extension"
}

func (GraphExtension) Hooks() []gen.Hook {
	return []gen.Hook{
		// This hook runs early, allowing graph modification
		GraphExtensionHook,
	}
}

func (GraphExtension) Annotations() []schema.Annotation {
	return nil
}

func (GraphExtension) Templates() []*gen.Template {
	return nil
}

func GraphExtensionHook(next gen.Generator) gen.Generator {
	return gen.GenerateFunc(func(g *gen.Graph) error {
		// Example 1: Log all nodes and their annotations
		for _, node := range g.Nodes {
			fmt.Printf("Processing node: %s\n", node.Name)
			
			// Check for multi_tenant annotation
			if isMultiTenant(node) {
				fmt.Printf("  -> Would add tenant_id field + index for multi-tenancy\n")
			}
			
			// Check for optimistic_lock annotation
			if hasOptimisticLock(node) {
				fmt.Printf("  -> Would add version field for optimistic locking\n")
			}
			
			// Print field annotations
			for _, field := range node.Fields {
				if ann := field.Annotations; ann != nil {
					for k, v := range ann {
						fmt.Printf("  Field %s: annotation %s = %v\n", field.Name, k, v)
					}
				}
			}
			
			// Print edge annotations
			for _, edge := range node.Edges {
				if ann := edge.Annotations; ann != nil {
					for k, v := range ann {
						fmt.Printf("  Edge %s: annotation %s = %v\n", edge.Name, k, v)
					}
				}
			}
		}
		
		// Example 2: Generate a summary file listing all models
		if err := generateModelSummary(g); err != nil {
			return err
		}
		
		return next.Generate(g)
	})
}

// isMultiTenant checks if a node has the multi_tenant annotation.
func isMultiTenant(node *gen.Type) bool {
	if ann := node.Annotations; ann != nil {
		if v, ok := ann["multi_tenant"]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return false
}

// hasOptimisticLock checks if a node has optimistic_lock annotation.
func hasOptimisticLock(node *gen.Type) bool {
	if ann := node.Annotations; ann != nil {
		if v, ok := ann["optimistic_lock"]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return false
}

// generateModelSummary generates a markdown file summarizing all models.
func generateModelSummary(g *gen.Graph) error {
	// This would write a file like:
	// # Data Model Summary
	// 
	// ## User
	// - Fields: id, email, name, ...
	// - Edges: posts, comments, followers, following
	// - Mixins: UUIDMixin, TimeMixin, SoftDeleteMixin
	//
	// ## Post
	// ...
	
	// For tutorial, we just log what we'd generate
	fmt.Printf("\n=== Model Summary (from GraphExtension) ===\n")
	fmt.Printf("Total nodes: %d\n", len(g.Nodes))
	for _, node := range g.Nodes {
		fmt.Printf("  - %s (%d fields, %d edges)\n", node.Name, len(node.Fields), len(node.Edges))
	}
	fmt.Printf("==========================================\n\n")
	
	return nil
}

// NewGraphExtension creates a new graph extension.
func NewGraphExtension() *GraphExtension {
	return &GraphExtension{}
}
