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
	if annotationBool(node.Annotations, "multi_tenant") {
		fmt.Printf("  [graph-extension] %s: multi-tenant -> would add tenant_id field\n", node.Name)
	}
	if annotationBool(node.Annotations, "optimistic_lock") {
		fmt.Printf("  [graph-extension] %s: optimistic-lock -> would add version field\n", node.Name)
	}

	for _, f := range node.Fields {
		if annotationHas(f.Annotations, "version") {
			fmt.Printf("  [graph-extension] %s.%s: version field detected\n", node.Name, f.Name)
		}
		if annotationHas(f.Annotations, "tenant_id") {
			fmt.Printf("  [graph-extension] %s.%s: tenant_id field detected\n", node.Name, f.Name)
		}
	}
}

// NewGraphExtension creates a new graph extension.
func NewGraphExtension() *GraphExtension {
	return &GraphExtension{}
}
