package extension

import (
	"fmt"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema"
)

// GraphExtension inspects the Ent graph during codegen and reports on
// annotations that would drive graph modifications (multi-tenancy,
// optimistic locking, etc.).
//
// Note: Ent v0.14.6's public API does not allow extensions to add new
// fields to gen.Type at runtime (gen.Field has unexported fields).
// GraphExtension therefore reports what modifications are warranted;
// the actual field additions must be made in the schema definitions.
type GraphExtension struct {
	entc.DefaultExtension
}

func (GraphExtension) Name() string {
	return "graph-extension"
}

// Hooks returns a hook that inspects the graph before template execution.
func (GraphExtension) Hooks() []gen.Hook {
	return []gen.Hook{
		GraphExtensionHook,
	}
}

func (GraphExtension) Annotations() []schema.Annotation {
	return nil
}

func (GraphExtension) Templates() []*gen.Template {
	return nil
}

// GraphExtensionHook inspects each node for graph-modification annotations.
func GraphExtensionHook(next gen.Generator) gen.Generator {
	return gen.GenerateFunc(func(g *gen.Graph) error {
		fmt.Println("\n=== GraphExtension: schema inspection ===")
		for _, node := range g.Nodes {
			inspectNode(node)
		}
		fmt.Println("=========================================")
		return next.Generate(g)
	})
}

// inspectNode reports annotations that would warrant graph modifications.
func inspectNode(node *gen.Type) {
	if ann := node.Annotations; ann != nil {
		if isMultiTenant(ann) {
			fmt.Printf("  [graph-extension] %s: multi-tenant -> would add tenant_id field\n", node.Name)
		}
		if hasOptimisticLock(ann) {
			fmt.Printf("  [graph-extension] %s: optimistic-lock -> would add version field\n", node.Name)
		}
	}

	for _, f := range node.Fields {
		if ann := f.Annotations; ann != nil {
			if _, ok := ann["version"]; ok {
				fmt.Printf("  [graph-extension] %s.%s: version field detected\n", node.Name, f.Name)
			}
			if _, ok := ann["tenant_id"]; ok {
				fmt.Printf("  [graph-extension] %s.%s: tenant_id field detected\n", node.Name, f.Name)
			}
		}
	}
}

func isMultiTenant(ann map[string]any) bool {
	v, ok := ann["multi_tenant"]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

func hasOptimisticLock(ann map[string]any) bool {
	v, ok := ann["optimistic_lock"]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

// NewGraphExtension creates a new graph extension.
func NewGraphExtension() *GraphExtension {
	return &GraphExtension{}
}
