package extension

import (
	"embed"
	"fmt"
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

//go:embed templates/builder/query.tmpl
var templateFS embed.FS

// TemplateExtension provides custom query template.
type TemplateExtension struct {
	entc.DefaultExtension
}

func (TemplateExtension) Name() string {
	return "template-extension"
}

func (e *TemplateExtension) Templates() []*gen.Template {
	queryTmpl := gen.NewTemplate("query")
	queryTmpl, err := queryTmpl.ParseFS(templateFS, "templates/builder/query.tmpl")
	if err != nil {
		panic(fmt.Sprintf("[%s] Failed to parse query template: %v", e.Name(), err))
	}

	return []*gen.Template{queryTmpl}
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
