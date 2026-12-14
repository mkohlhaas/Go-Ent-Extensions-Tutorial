package template

import (
	"embed"
	"entgo.io/ent/entc/gen"
	"text/template"
)

//go:embed override/*.tmpl
var OverrideFS embed.FS

// FuncMap provides template functions for overrides.
var FuncMap = template.FuncMap{}

// OverrideTemplates returns all template overrides for codegen.
func OverrideTemplates() []*gen.Template {
	return []*gen.Template{
		// User template overrides
		mustParse(gen.NewTemplate("user/query/extra").Funcs(FuncMap).ParseFS(OverrideFS, "override/user.go.tmpl")),
		mustParse(gen.NewTemplate("user/mutation/extra").Funcs(FuncMap).ParseFS(OverrideFS, "override/user.go.tmpl")),
		
		// Post template overrides
		mustParse(gen.NewTemplate("post/query/extra").Funcs(FuncMap).ParseFS(OverrideFS, "override/post.go.tmpl")),
		mustParse(gen.NewTemplate("post/mutation/extra").Funcs(FuncMap).ParseFS(OverrideFS, "override/post.go.tmpl")),
		
		// Comment template overrides
		mustParse(gen.NewTemplate("comment/query/extra").Funcs(FuncMap).ParseFS(OverrideFS, "override/comment.go.tmpl")),
		mustParse(gen.NewTemplate("comment/mutation/extra").Funcs(FuncMap).ParseFS(OverrideFS, "override/comment.go.tmpl")),
	}
}

func mustParse(t *gen.Template, err error) *gen.Template {
	if err != nil {
		panic(err)
	}
	return t
}
