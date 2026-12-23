# Ent Extensions Tutorial

A comprehensive tutorial repository demonstrating all 4 extension mechanisms in [Ent](https://entgo.io/) **v0.14.6**.

## Extension Mechanisms Covered

<table style="font-size: 0.7em;">
  <thead>
    <tr>
      <th>#</th>
      <th>Mechanism</th>
      <th>Directory</th>
      <th>Complexity</th>
      <th>Use Case</th>
      <th>Status</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td>1</td>
      <td><strong>Mixins</strong></td>
      <td><code>ent/mixin/</code></td>
      <td>⭐ Easy</td>
      <td>Reusable field/edge groups</td>
      <td>✅ Done</td>
    </tr>
    <tr>
      <td>2</td>
      <td><strong>Template Overrides</strong></td>
      <td><code>ent/extension/templates/builder/</code></td>
      <td>⭐⭐ Medium</td>
      <td>Custom Query/Mutation methods via TemplateExtension</td>
      <td>⏳ Pending</td>
    </tr>
    <tr>
      <td>3</td>
      <td><strong>Annotations</strong></td>
      <td>Schema files</td>
      <td>⭐⭐ Medium</td>
      <td>Metadata for codegen</td>
      <td>⏳ Pending</td>
    </tr>
    <tr>
      <td>4</td>
      <td><strong>entc.Extensions</strong></td>
      <td><code>ent/extension/</code></td>
      <td>⭐⭐⭐ Advanced</td>
      <td>Full codegen plugins: hooks, graph inspection, generate extra files</td>
      <td>⏳ Pending</td>
    </tr>
  </tbody>
</table>

---

## Schema Diagram

The tutorial defines three core entities — `User`, `Post`, and `Comment` — each composed of the `UUIDMixin`, `TimeMixin`, and `SoftDeleteMixin` mixins.

```mermaid
erDiagram
    %% Core entities
    User ||--o{ Post : authors
    User ||--o{ Comment : authors
    Post ||--o{ Comment : has
    %% Self-referencing relationships
    User ||--o{ User : follows
    Comment ||--o{ Comment : replies_to

    %% Fields inherited from mixins are shown on each entity for clarity.
    %% Mixins applied to every entity: UUIDMixin (id), TimeMixin (created_at, updated_at),
    %% SoftDeleteMixin (deleted_at).

    User {
        uuid id PK "Globally unique identifier"
        string email UK "User's email address"
        string name "User's display name"
        string bio "User's biography"
        int age "User's age"
        json metadata "Flexible metadata storage"
        enum status "Account status"
        string external_id UK "External system identifier"
        datetime created_at "Timestamp when the record was created"
        datetime updated_at "Timestamp when the record was last updated"
        datetime deleted_at "Timestamp when the record was soft-deleted"
    }

    Post {
        uuid id PK "Globally unique identifier"
        string title
        text content
        bool published
        datetime published_at
        int view_count
        json tags
        enum visibility
        datetime created_at "Timestamp when the record was created"
        datetime updated_at "Timestamp when the record was last updated"
        datetime deleted_at "Timestamp when the record was soft-deleted"
    }

    Comment {
        uuid id PK "Globally unique identifier"
        text content
        bool edited
        datetime created_at "Timestamp when the record was created"
        datetime updated_at "Timestamp when the record was last updated"
        datetime deleted_at "Timestamp when the record was soft-deleted"
    }
```

### Relationships

| Relationship | Cardinality | Description |
|--------------|-------------|-------------|
| `User` → `Post` | 1:N | A user authors many posts |
| `User` → `Comment` | 1:N | A user writes many comments |
| `Post` → `Comment` | 1:N | A post has many comments |
| `User` → `User` | 1:N | A user follows many users (followers/following) |
| `Comment` → `Comment` | 1:N | A comment has many replies (threaded) |

---

## Quick Start

```bash
cd ent-extensions-tutorial

# Install dependencies
make deps

# Generate Ent code (runs codegen with all extensions)
make generate

# Run the tutorial
make run
```

**Requirements**: Go 1.27.5+ (see `go.mod`). `golang.org/x/tools v0.54.0` is pinned as an indirect dependency for Ent v0.14.6 compatibility.

---

## 1. Mixins (`ent/mixin/`)

**Purpose**: Compose reusable schema components.

### Available Mixins

| Mixin | Provides | Use Case |
|-------|----------|----------|
| `TimeMixin` | `created_at`, `updated_at` | Audit timestamps |
| `SoftDeleteMixin` | `deleted_at` | Soft deletion pattern |
| `UUIDMixin` | `id` (UUID) | Distributed systems |

> **`Optional()` vs `Nillable()`**: see [`docs/OPTIONAL_VS_NILLABLE.md`](docs/OPTIONAL_VS_NILLABLE.md) for why `SoftDeleteMixin`'s `deleted_at` field needs both — `Optional()` makes the SQL column nullable, while `Nillable()` makes the generated Go field a pointer (`*time.Time`).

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

> **Graph vs node templates**: see [`docs/GRAPH_VS_NODE_TEMPLATES.md`](docs/GRAPH_VS_NODE_TEMPLATES.md) for how to tell whether an Ent template runs per entity (`gen.Type`) or for the whole graph (`gen.Graph`).
>
> **Mixins and the default `id` field**: see [`docs/MIXIN_ID_FIELD.md`](docs/MIXIN_ID_FIELD.md) for why a mixin-provided `id` field (e.g. `UUIDMixin`) replaces — rather than clashes with — Ent's default primary key.

---

## 2. Template Overrides (`ent/extension/templates/builder/`)

**Purpose**: Add custom methods to generated Query/Mutation builders.

**How it works in Ent v0.14.6**: Create an `entc.Extension` that provides custom templates via the `Templates()` method. The extension replaces the default `query.tmpl` and/or `mutation.tmpl` templates.

### Working Implementation

```
ent/extension/
├── template_extension.go     # TemplateExtension providing custom templates
└── templates/builder/
    ├── query.tmpl           # Custom query builder (adds Active, Search, Paginate, WithSoftDelete)
    └── mutation.tmpl        # Custom mutation builder (adds WithSoftDelete, MarkAsActive, MarkAsBanned, SetExternalIDIfNotSet)
```

### Generated Custom Methods

```go
// Query extensions (generated by TemplateExtension)
user.Query().Active()           // filters by status=active + not deleted
user.Query().Search("alice")    // searches name field
user.Query().Paginate(1, 10)    // pagination
user.Query().WithSoftDelete()   // includes soft-deleted records
post.Query().WithSoftDelete()   // includes soft-deleted records
comment.Query().Paginate(1, 5)  // pagination (no name/status)
comment.Query().WithSoftDelete() // includes soft-deleted records
```

### Registration

In `cmd/generate/main.go`:
```go
entc.Extensions(extension.Extensions()...)  // Includes TemplateExtension
```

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
        "generate_helper":  true,  // Triggers FindBy<Field> helper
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
| `generate_dto` | Schema | AnnotationExtension | Generate DTO struct |
| `audit_log` | Schema | AnnotationExtension | Generate audit triggers |
| `searchable` | Field | AnnotationExtension | Generate case-insensitive search helpers (`ent/search/<entity>_search.go`) |
| `filterable` | Field | AnnotationExtension | Generate equality filter predicates (`ent/filter/<entity>_filter.go`) |
| `generate_helper` | Field | AnnotationExtension | Generate `FindByX` finder helpers (`ent/helper/<entity>_helper.go`) |
| `cascade_delete` | Edge | AnnotationExtension | Generate `ON DELETE CASCADE` SQL (`ent/migrate/cascade_delete.sql`) |

Not yet implemented (API-limited, logged by GraphExtension): `multi_tenant`, `optimistic_lock`.
Ent v0.14.6 does not allow extensions to add new fields to `gen.Type` at runtime, so these are reported by `GraphExtension` but must be added to the schema definitions directly.

---

## 4. entc.Extensions (`ent/extension/`)

**Purpose**: Full codegen plugins that can modify the graph, generate files, and hook into the pipeline.

### Extension Types

#### AnnotationExtension (`annotation_extension.go`)
- Reads annotations from schemas/fields/edges
- Generates additional files (DTOs, SQL triggers)
- Runs after graph is built

#### GraphExtension (`graph_extension.go`)
- Inspects the graph before template execution
- Logs annotations that would drive graph modifications (multi-tenancy, optimistic locking)
- Documents Ent v0.14.6 API limitation: gen.Field has unexported fields, so extensions cannot add fields programmatically

### Extension Capabilities

```go
// GraphExtension inspects nodes and logs annotations:
// 1. Logs multi_tenant annotation -> would add tenant_id field (API limitation: cannot add fields)
// 2. Logs optimistic_lock annotation -> would add version field (API limitation: cannot add fields)
// 3. Reports all field and edge annotations
func GraphExtensionHook(next gen.Generator) gen.Generator {
    return gen.GenerateFunc(func(g *gen.Graph) error {
        for _, node := range g.Nodes {
            inspectNode(node)
        }
        return next.Generate(g)
    })
}
```

AnnotationExtension actually generates files:

```go
// generateDTOFile writes ent/dto/<entity>_dto.go (excludes pii fields)
// generateAuditLogSQL writes ent/migrate/audit_<table>.sql (triggers)
func AnnotationExtensionHook(next gen.Generator) gen.Generator {
    return gen.GenerateFunc(func(g *gen.Graph) error {
        for _, node := range g.Nodes {
            if shouldGenerateDTO(node) {
                generateDTOFile(g, node)
            }
            if shouldAuditLog(node) {
                generateAuditLogSQL(g, node)
            }
        }
        return next.Generate(g)
    })
}
```

### Registration

In `cmd/generate/main.go`:
```go
entc.Extensions(extension.Extensions()...)
```

---

## Project Structure

```
ent-extensions-tutorial/
├── cmd/
│   ├── generate/main.go     # Codegen entry point with extensions (entc.Extensions)
│   └── tutorial/main.go     # Interactive demo program
├── ent/
│   ├── schema/              # Schema definitions (hand-written)
│   │   ├── user.go          # Uses mixins + annotations
│   │   ├── post.go          # Uses mixins + annotations
│   │   ├── comment.go       # Uses mixins + annotations
│   │   └── annotation.go    # SimpleAnnotation helper
│   ├── mixin/               # Reusable schema components (hand-written)
│   │   ├── time_mixin.go
│   │   ├── soft_delete_mixin.go
│   │   └── uuid_mixin.go
│   ├── extension/           # entc.Extension plugins (hand-written)
│   │   ├── annotation_extension.go  # Reads annotations; generates DTO/audit files
│   │   ├── graph_extension.go       # Inspects graph; reports API limitations
│   │   ├── template_extension.go    # Custom query and mutation templates
│   │   ├── templates/builder/
│   │   │   ├── query.tmpl          # Custom query methods (WithSoftDelete, Active, Search, Paginate)
│   │   │   └── mutation.tmpl       # Custom mutation methods
│   │   └── extensions.go            # Extension registry
│   ├── template/            # Reference template overrides (not registered)
│   │   └── override/
│   │       ├── user.go.tmpl
│   │       ├── post.go.tmpl
│   │       └── comment.go.tmpl
│   ├── hook/                # Generated hooks
│   ├── migrate/             # Generated migration helpers
│   ├── predicate/           # Generated predicates
│   ├── runtime/             # Generated runtime
│   ├── enttest/             # Generated test helpers
│   ├── user/, post/, comment/  # Generated entity clients
│   ├── client.go            # Generated Ent client
│   ├── ent.go               # Generated ent config
│   ├── mutation.go          # Generated mutations
│   ├── tx.go                # Generated transactions
│   └── runtime.go           # Generated runtime helpers
├── go.mod
├── go.sum
├── Makefile                 # codegen, build, test, CI targets
├── GO_VERSION_NOTE.md       # Go version compatibility notes
└── README.md
```

---

## Running the Tutorial

```bash
# 1. Generate code (includes all extensions)
make generate

# 2. Run demo
make run
```

### Using the Makefile

A `Makefile` is provided to automate common tasks:

```bash
# See all available targets
make help

# Install deps, run codegen, build, and test (default target)
make

# Install dependencies
make deps

# Run Ent codegen with all 4 extensions (mixins, templates, annotations, entc.Extensions)
make generate

# Regenerate code, then run the tutorial demo
make run

# Build, test, vet
make build
make test
make vet

# Format Go source
make fmt

# Clean build cache
make clean

# Remove all Ent-generated code under ent/ (keeps schema/, mixin/, extension/, template/)
make clean-all
```

**Expected Output**:
```
=== Ent Extensions Tutorial ===

--- 1. Mixins Demo ---
Created user: Alice (ID: 550e8400-e29b-41d4-a716-446655440000)
  created_at: 2024-01-15 10:30:00 +0000 UTC
  updated_at: 2024-01-15 10:30:00 +0000 UTC
  deleted_at: <nil> (nil = not deleted)

--- 2. Annotations Demo ---
User schema annotations: 1 annotation groups
  Group 0: map[audit_log:true generate_dto:true multi_tenant:true table_prefix:app_]

--- 2b. Template Overrides DEMO (WORKING!) ---
  User.Active(): 1 active users
  User.Search('alice'): 1 results
  User.Paginate(1, 10): 1 users
  User.WithSoftDelete(): 1 users (including deleted)
  Post.WithSoftDelete(): 1 posts
  Comment.WithSoftDelete(): 1 comments
  Comment.Paginate(1, 5): 1 comments

--- 3. Hooks Demo (from Mixins) ---
User before update: updated_at = 2024-01-15 10:30:00 +0000 UTC
User after update: updated_at = 2024-01-15 10:30:05 +0000 UTC
...
```

---

## Learning Path

1. **Start with Mixins** - Understand composition, look at `ent/mixin/` and `ent/schema/user.go`
2. **Template Overrides** - See `ent/extension/template_extension.go` and `ent/extension/templates/builder/query.tmpl`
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

### Add a Template Override (v0.14.6 way)
```go
// 1. Create ent/extension/templates/builder/custom.tmpl
// 2. Add to TemplateExtension.Templates() in ent/extension/template_extension.go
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
        Hooks: []gen.Hook{
            func(next gen.Generator) gen.Generator {
                return gen.GenerateFunc(func(g *gen.Graph) error {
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
