# Ent Extensions Tutorial

A comprehensive tutorial repository demonstrating all 4 extension mechanisms in [Ent](https://entgo.io/).

## Extension Mechanisms Covered

| # | Mechanism | Directory | Complexity | Use Case |
|---|-----------|-----------|------------|----------|
| 1 | **Mixins** | `ent/mixin/` | ⭐ Easy | Reusable field/edge groups |
| 2 | **Template Overrides** | `ent/template/override/` | ⭐⭐ Medium | Custom generated methods |
| 3 | **Annotations** | Schema files | ⭐⭐ Medium | Metadata for codegen |
| 4 | **entc.Extensions** | `ent/extension/` | ⭐⭐⭐ Advanced | Full codegen plugins |

---

## Quick Start

```bash
cd ent-extensions-tutorial

# Install dependencies
go mod tidy

# Generate Ent code (runs codegen with all extensions)
go generate ./ent

# Run the tutorial
go run ./cmd/tutorial
```

---

## 1. Mixins (`ent/mixin/`)

**Purpose**: Compose reusable schema components.

### Available Mixins

| Mixin | Provides | Use Case |
|-------|----------|----------|
| `TimeMixin` | `created_at`, `updated_at` | Audit timestamps |
| `SoftDeleteMixin` | `deleted_at` | Soft deletion pattern |
| `UUIDMixin` | `id` (UUID) | Distributed systems |

### Usage

```go
// In any schema
func (User) Mixin() []ent.Mixin {
    return []ent.Mixin{
        mixin.UUIDMixin{},      // UUID primary key
        mixin.TimeMixin{},      // Timestamps
        mixin.SoftDeleteMixin{}, // Soft delete
    }
}
```

**Key Features**:
- Zero codegen customization needed
- Composable - use any combination
- Can include `Hooks()` for mutation logic
- Type-safe - fields appear on generated structs

---

## 2. Template Overrides (`ent/template/override/`)

**Purpose**: Add custom methods to generated builders (Query, Mutation, Entity).

### Structure

```
ent/template/override/
├── user.go.tmpl      # UserQuery + UserMutation extensions
├── post.go.tmpl      # PostQuery + PostMutation extensions
└── comment.go.tmpl   # CommentQuery + CommentMutation extensions
```

### Example Generated Methods

```go
// Query extensions (from user.go.tmpl)
user.Query().FindByExternalID("ext_123")
user.Query().FindByEmail("alice@example.com")
user.Query().Active()           // status=active + not deleted
user.Query().Search("alice")    // name OR email contains
user.Query().Paginate(1, 20)

// Mutation extensions (from user.go.tmpl)
user.Update().MarkAsActive()
user.Update().MarkAsBanned()
user.Mutation().SetExternalIDIfNotSet("ext_123")

// Post extensions (from post.go.tmpl)
post.Query().Published().Recent()
post.Query().ByAuthor(authorID)
post.Query().ByTag("go")
post.Update().Publish()           // sets published=true + published_at=now
post.Update().IncrementViewCount()
post.Update().AddTag("ent")
```

### Registration

In `ent/generate.go`:
```go
entc.Template(templateOverrideTemplates()...)
```

---

## 3. Annotations (Schema Files)

**Purpose**: Attach metadata to schemas, fields, and edges for codegen consumption.

### Schema-Level Annotations

```go
func (User) Annotations() []ent.Annotation {
    return []ent.Annotation{
        map[string]interface{}{
            "table_prefix": "app_",
            "audit_log":    true,
            "generate_dto": true,
            "multi_tenant": true,  // Triggers GraphExtension
        },
    }
}
```

### Field-Level Annotations

```go
field.String("email").
    Annotations(map[string]interface{}{
        "pii":              true,
        "validation":       "email",
        "generate_helper":  true,  // Triggers FindByEmail method
    })
```

### Edge-Level Annotations

```go
edge.To("posts", Post.Type).
    Annotations(map[string]interface{}{
        "cascade_delete": true,
    })
```

### Annotation Reference

| Key | Scope | Consumed By | Effect |
|-----|-------|-------------|--------|
| `pii` | Field | AnnotationExtension | Exclude from DTOs |
| `searchable` | Field | AnnotationExtension | Add to search index |
| `filterable` | Field | Template/Extension | Generate filter methods |
| `generate_helper` | Field | Template | Generate FindByXXX method |
| `cascade_delete` | Edge | Extension | Generate ON DELETE CASCADE |
| `generate_dto` | Schema | Extension | Generate DTO struct |
| `audit_log` | Schema | Extension | Generate audit triggers |
| `multi_tenant` | Schema | GraphExtension | Add tenant_id field + index |
| `optimistic_lock` | Field | GraphExtension | Add version field |

---

## 4. entc.Extensions (`ent/extension/`)

**Purpose**: Full codegen plugins that can modify the graph, generate files, and hook into the pipeline.

### Extension Types

#### AnnotationExtension (`annotation_extension.go`)
- Reads annotations from schemas/fields/edges
- Generates additional files (DTOs, SQL triggers)
- Runs after graph is built

#### GraphExtension (`graph_extension.go`)
- Modifies the graph **before** template execution
- Adds fields/edges/indexes to nodes programmatically
- Example: Auto-adds `version` field for optimistic locking
- Example: Auto-adds `tenant_id` for multi-tenancy

### Extension Capabilities

```go
// In a hook, you can:
func GraphExtensionHook(next entc.Generator) entc.Generator {
    return entc.GenerateFunc(func(g *gen.Graph) error {
        // 1. Modify existing nodes
        for _, node := range g.Nodes {
            addOptimisticLockField(node)
        }
        
        // 2. Add new nodes (entire schemas)
        g.Nodes = append(g.Nodes, newGeneratedNode)
        
        // 3. Generate arbitrary files
        generateModelSummary(g)
        generateOpenAPISpec(g)
        generateGraphQLResolvers(g)
        
        return next.Generate(g)
    })
}
```

### Registration

In `ent/generate.go`:
```go
entc.Extensions(extension.Extensions()...)
```

---

## Project Structure

```
ent-extensions-tutorial/
├── ent/
│   ├── schema/              # Schema definitions
│   │   ├── user.go          # Uses mixins + annotations
│   │   ├── post.go          # Uses mixins + annotations
│   │   └── comment.go       # Uses mixins + annotations
│   ├── mixin/               # Reusable schema components
│   │   ├── time_mixin.go
│   │   ├── soft_delete_mixin.go
│   │   └── uuid_mixin.go
│   ├── template/
│   │   ├── template.go      # Template helper functions
│   │   └── override/        # Template overrides
│   │       ├── user.go.tmpl
│   │       ├── post.go.tmpl
│   │       └── comment.go.tmpl
│   ├── extension/           # entc.Extension plugins
│   │   ├── annotation_extension.go
│   │   ├── graph_extension.go
│   │   └── extensions.go    # Registry
│   └── generate.go          # Codegen entry point
├── cmd/tutorial/
│   └── main.go              # Demo program
└── go.mod
```

---

## Running the Tutorial

```bash
# 1. Generate code (includes all extensions)
go generate ./ent

# 2. Run demo
go run ./cmd/tutorial
```

**Expected Output**:
```
=== Ent Extensions Tutorial ===

--- 1. Mixins Demo ---
Created user: Alice (ID: 550e8400-e29b-41d4-a716-446655440000)
  created_at: 2024-01-15 10:30:00 +0000 UTC
  updated_at: 2024-01-15 10:30:00 +0000 UTC
  deleted_at: <nil> (nil = not deleted)

--- 2. Template Overrides Demo ---
Custom query methods generated by template overrides:
  FindByExternalID: Alice
  FindByEmail: Alice
  Active users: 1
  Search 'alice': 1 results
  Published posts (recent): 2
  Posts by author: 3
  Posts with tag 'go': 1
  Top-level comments: 0

--- 3. Annotations Demo ---
User schema annotations: 1 annotation groups
  Group 0: map[audit_log:true generate_dto:true multi_tenant:true table_prefix:app_]

Annotations drive code generation:
  - pii: true -> Exclude from generated DTOs
  - searchable: true -> Add to search index generation
  ...

--- 4. Hooks Demo (from Mixins) ---
User before update: updated_at = 2024-01-15 10:30:00 +0000 UTC
User after update: updated_at = 2024-01-15 10:30:05 +0000 UTC

Soft deleting user...
Soft-deleted user not found in default query (hook would filter it)

User after MarkAsActive: status = active, deleted_at = <nil>
User after MarkAsBanned: status = banned

Post after Publish: published = true, published_at = 2024-01-15 10:30:10 +0000 UTC
Post after 5 view increments: view_count = 5
```

---

## Learning Path

1. **Start with Mixins** - Understand composition, look at `ent/mixin/` and `ent/schema/user.go`
2. **Template Overrides** - See `ent/template/override/user.go.tmpl` and generated methods in `main.go`
3. **Annotations** - Check schema files for `Annotations()` and field `.Annotations()`
4. **Extensions** - Study `ent/extension/annotation_extension.go` and `graph_extension.go`

---

## Extending Further

### Add a New Mixin
```go
// ent/mixin/tenant_mixin.go
type TenantMixin struct{ mixin.Schema }
func (TenantMixin) Fields() []ent.Field {
    return []ent.Field{
        field.String("tenant_id").NotEmpty(),
    }
}
```

### Add a Template Override
```bash
# 1. Create ent/template/override/newtype.go.tmpl
# 2. Register in ent/generate.go templateOverrideTemplates()
```

### Add an Annotation
```go
// In schema
field.String("ssn").Annotations(map[string]interface{}{
    "encrypted": true,
    "pii":       true,
})

// In extension - read and act on it
if v, ok := field.Annotations["encrypted"]; ok && v.(bool) {
    generateEncryptionCode(field)
}
```

### Create a Full Plugin
```go
// ent/extension/my_plugin.go
func MyPlugin() *entc.Extension {
    return &entc.Extension{
        Name: "my-plugin",
        Hooks: []entc.Hook{
            func(next entc.Generator) entc.Generator {
                return entc.GenerateFunc(func(g *gen.Graph) error {
                    // Full access to graph, templates, config
                    return next.Generate(g)
                })
            },
        },
    }
}
```

---

## Resources

- [Ent Documentation](https://entgo.io/docs/)
- [Schema Definition](https://entgo.io/docs/schema-definition)
- [Code Generation](https://entgo.io/docs/codegen)
- [Template Overrides](https://entgo.io/docs/template-overrides)
- [Annotations](https://entgo.io/docs/annotations)
- [Extensions](https://entgo.io/docs/extensions)
- [Hooks](https://entgo.io/docs/hooks)

---

## License

MIT - Feel free to use as a learning reference or starting point for your projects.
