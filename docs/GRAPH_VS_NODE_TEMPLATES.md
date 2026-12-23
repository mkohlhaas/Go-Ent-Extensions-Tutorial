# Graph-Based vs Node-Based Templates in Ent

## Summary

In Ent codegen (v0.14.6), every template is executed against either a **single entity (node)** or the **entire schema graph**. The distinction determines:

- how many times the template runs,
- what data object it receives,
- how many output files it produces,
- which template variables (`$.`) are available.

## The quick tell: the `gotype` directive

At the top of every Ent template file there is a `gotype` comment that documents which one it is:

```go
{{/* gotype: entgo.io/ent/entc/gen.Type */}}   // node-based  (per entity)
{{/* gotype: entgo.io/ent/entc/gen.Graph */}}   // graph-based (whole graph)
```

## Node-based templates (`gen.Type`)

| Property | Description |
|---|---|
| `gotype` | `entgo.io/ent/entc/gen.Type` |
| Executed against | Each entity/schema in the graph (once per node) |
| Output files | One file per entity (e.g. `user_query.go`, `post_query.go`) |
| Template data | A single `*gen.Type` |
| Typical variables | `$.Name`, `$.Fields`, `$.Edges`, `$.QueryName`, `$.QueryReceiver`, `$.Storage`, `$.HasOneFieldID` |

**Example from this repo** — `ent/extension/templates/builder/query.tmpl`:

```go
{{/* gotype: entgo.io/ent/entc/gen.Type */}}

{{ define "query" }}
{{ $pkg := base $.Config.Package }}
{{ $builder := $.QueryName }}
{{ $receiver := $.QueryReceiver }}
// {{ $builder }} is the builder for querying {{ $.Name }} entities.
type {{ $builder }} struct { ... }
{{ end }}
```

It references per-entity properties (`$.Name`, `$.Fields`, `$.Edges`) and produces `user_query.go`, `post_query.go`, `comment_query.go` separately.

## Graph-based templates (`gen.Graph`)

| Property | Description |
|---|---|
| `gotype` | `entgo.io/ent/entc/gen.Graph` |
| Executed against | The whole graph (once total) |
| Output files | One file for the entire graph (e.g. `mutation.go`, `client.go`, `ent.go`, `tx.go`) |
| Template data | The whole `*gen.Graph` |
| Typical variables | `$.Nodes`, `$.MutableNodes`, `$.Config`, `$.Package` |

**Example from this repo** — `ent/extension/templates/builder/mutation.tmpl`:

```go
{{/* gotype: entgo.io/ent/entc/gen.Graph */}}

{{ define "mutation" }}
{{ $pkg := base $.Config.Package }}
{{ template "header" $ }}
{{ range $n := $.Nodes }}
{{ $mutation := $n.MutationName }}
// {{ $mutation }} represents an operation that mutates the {{ $n.Name }} nodes in the graph.
type {{ $mutation }} struct { ... }
{{ end }}
{{ end }}
```

It loops over `$.Nodes` and `$.MutableNodes` to emit every entity's mutation type into a single `mutation.go` file.

## How Ent decides at codegen time

The relevant logic lives in `gen/graph.go`:

- **Node templates** (`gen.Templates`, a list of `TypeTemplate`) are executed once per node in `generate()`:
  ```go
  for _, n := range g.Nodes {
      for _, tmpl := range Templates {
          templates.ExecuteTemplate(b, tmpl.Name, n)  // data = *Type
          assets.add(..., tmpl.Format(n))             // one file per node
      }
  }
  ```

- **Graph templates** (`gen.GraphTemplates` + external templates from extensions) are executed once with the whole graph:
  ```go
  for _, tmpl := range append(GraphTemplates, external...) {
      templates.ExecuteTemplate(b, tmpl.Name, g)  // data = *Graph
      assets.add(..., tmpl.Format)                // one file total
  }
  ```

Extensions implementing `entc.Extension.Templates()` register **graph templates**. Ent executes each once with `*gen.Graph` as data (see `gen/graph.go:261`). A graph template can still emit per-entity content by ranging over `$.Nodes` — that's what `mutation.tmpl` does — but it writes a single output file.

## Quick decision checklist

When looking at an unknown `.tmpl` file, check in order:

1. **Read the first `gotype` comment.**
   - `gen.Type` → node-based.
   - `gen.Graph` → graph-based.

2. **If there is no `gotype` comment, inspect the top-level variables.**
   - Uses `$.Name`, `$.Fields`, `$.Edges` → node-based.
   - Uses `$.Nodes`, `$.MutableNodes` → graph-based.

3. **Inspect the output file pattern.**
   - `tmpl.Format(n)` → one file per node → node-based.
   - `tmpl.Format` (constant) → one file total → graph-based.

## Repo-specific mapping

| Template file | `gotype` | Kind | Output |
|---|---|---|---|
| `ent/extension/templates/builder/query.tmpl` | `gen.Type` | Node-based | `<entity>_query.go` (per entity) |
| `ent/extension/templates/builder/mutation.tmpl` | `gen.Graph` | Graph-based | `mutation.go` (one file, all entities) |

## References

- Ent source: `entgo.io/ent@v0.14.6/entc/gen/template.go` — `TypeTemplate` / `GraphTemplate` structs.
- Ent source: `entgo.io/ent@v0.14.6/entc/gen/graph.go` — `generate()` execution loop.
- Ent docs: https://entgo.io/docs/template-overrides
- Ent docs: https://entgo.io/docs/extensions
