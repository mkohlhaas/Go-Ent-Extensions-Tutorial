package extension

import (
	"embed"
	"fmt"
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

//go:embed templates/builder/query.tmpl templates/builder/mutation.tmpl
var templateFS embed.FS

// TemplateExtension provides custom query and mutation templates.
type TemplateExtension struct {
	entc.DefaultExtension
}

func (TemplateExtension) Name() string {
	return "template-extension"
}

func (e *TemplateExtension) Templates() []*gen.Template {
	templates := make([]*gen.Template, 0, 2)

	for _, name := range []string{"query", "mutation"} {
		path := fmt.Sprintf("templates/builder/%s.tmpl", name)
		tmpl := gen.NewTemplate(name)
		_, err := tmpl.ParseFS(templateFS, path)
		if err != nil {
			panic(fmt.Sprintf("[%s] Failed to parse %s: %v", e.Name(), path, err))
		}
		templates = append(templates, tmpl)
	}

	return templates
}

func (TemplateExtension) Hooks() []gen.Hook {
	return nil
}

func (TemplateExtension) Annotations() []entc.Annotation {
	return nil
}

func (TemplateExtension) Options() []entc.Option {
	return nil
}

// NewTemplateExtension creates a new template extension.
func NewTemplateExtension() *TemplateExtension {
	return &TemplateExtension{}
}
