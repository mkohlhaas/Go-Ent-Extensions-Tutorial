package extension

import (
	"entgo.io/ent/entc"
)

// Extensions returns all custom extensions for this project.
// Register them in ent/generate.go
func Extensions() []entc.Extension {
	return []entc.Extension{
		NewAnnotationExtension(),
		NewGraphExtension(),
		NewTemplateExtension(),
		// Add more extensions here as needed
	}
}
