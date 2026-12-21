package main

import (
	"context"
	"fmt"
	"log"

	"ent-extensions-tutorial/ent"
	"ent-extensions-tutorial/ent/mixin"
	"ent-extensions-tutorial/ent/schema"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	ctx := context.Background()

	// Create an in-memory SQLite database for demonstration
	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		log.Fatalf("failed opening connection to sqlite: %v", err)
	}
	defer func() { _ = client.Close() }()

	// Run the auto migration tool
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	fmt.Println("=== Ent Extensions Tutorial ===")
	fmt.Println()

	// 1. Demonstrate Mixins
	demonstrateMixins(ctx, client)

	// 2. Demonstrate Annotations usage
	demonstrateAnnotations(ctx, client)

	// 2b. Demonstrate WORKING Template Overrides
	demonstrateWorkingTemplateOverrides(ctx, client)

	// 3. Demonstrate Hooks (from mixins)
	demonstrateHooks(ctx, client)

	// 4. Explain Template Overrides
	explainTemplateOverrides()

	// 5. Explain Extensions
	explainExtensions()

	fmt.Println("\n=== Tutorial Complete ===")
}

func demonstrateMixins(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 1. Mixins Demo ---")

	// Create a user - UUIDMixin provides ID, TimeMixin provides timestamps, SoftDeleteMixin provides deleted_at
	user, err := client.User.Create().
		SetEmail("alice@example.com").
		SetName("Alice").
		SetAge(30).
		SetBio("Software engineer").
		SetStatus("active").
		SetExternalID("ext_12345").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating user: %v", err)
	}

	fmt.Printf("Created user: %s (ID: %s)\n", user.Name, user.ID)
	fmt.Printf("  created_at: %v\n", user.CreatedAt)
	fmt.Printf("  updated_at: %v\n", user.UpdatedAt)
	fmt.Printf("  deleted_at: %v (nil = not deleted)\n", user.DeletedAt)

	_ = mixin.TimeMixin{}
	_ = mixin.UUIDMixin{}
	_ = mixin.SoftDeleteMixin{}
}

// func demonstrateAnnotations(ctx context.Context, client *ent.Client) {
func demonstrateAnnotations(_ context.Context, _ *ent.Client) {
	fmt.Println("\n--- 2. Annotations Demo ---")

	userSchema := schema.User{}
	annotations := userSchema.Annotations()
	fmt.Printf("User schema annotations: %d annotation groups\n", len(annotations))
	for i, ann := range annotations {
		fmt.Printf("  Group %d: %v\n", i, ann)
	}

	fmt.Println("\nAnnotations drive code generation:")
	fmt.Println("  - pii: true -> Exclude from generated DTOs")
	fmt.Println("  - searchable: true -> Add to search index generation")
	fmt.Println("  - filterable: true -> Generate filter methods")
	fmt.Println("  - cascade_delete: true -> Generate ON DELETE CASCADE SQL")
	fmt.Println("  - generate_helper: true -> Generate FindByXXX helper methods")
	fmt.Println("  - generate_dto: true -> Generate DTO struct")
	fmt.Println("  - audit_log: true -> Generate audit triggers")
	fmt.Println("  - multi_tenant: true -> Add tenant_id field + index (via graph extension)")
}

func demonstrateWorkingTemplateOverrides(ctx context.Context, client *ent.Client) {
	fmt.Println("\n--- 2b. Template Overrides DEMO (WORKING!) ---")

	// User custom methods
	users, _ := client.User.Query().Active().All(ctx)
	fmt.Printf("  User.Active(): %d active users\n", len(users))

	users, _ = client.User.Query().Search("alice").All(ctx)
	fmt.Printf("  User.Search('alice'): %d results\n", len(users))

	users, _ = client.User.Query().Paginate(1, 10).All(ctx)
	fmt.Printf("  User.Paginate(1, 10): %d users\n", len(users))

	users, _ = client.User.Query().WithSoftDelete().All(ctx)
	fmt.Printf("  User.WithSoftDelete(): %d users (including deleted)\n", len(users))

	// Post custom methods
	posts, _ := client.Post.Query().WithSoftDelete().All(ctx)
	fmt.Printf("  Post.WithSoftDelete(): %d posts\n", len(posts))

	// Comment custom methods
	comments, _ := client.Comment.Query().WithSoftDelete().All(ctx)
	fmt.Printf("  Comment.WithSoftDelete(): %d comments\n", len(comments))

	comments, _ = client.Comment.Query().Paginate(1, 5).All(ctx)
	fmt.Printf("  Comment.Paginate(1, 5): %d comments\n", len(comments))
}

func demonstrateHooks(ctx context.Context, client *ent.Client) {
	fmt.Println("\n--- 3. Hooks Demo (from Mixins) ---")

	user, _ := client.User.Query().First(ctx)
	fmt.Printf("User before update: updated_at = %v\n", user.UpdatedAt)

	user, _ = user.Update().SetBio("Updated bio").Save(ctx)
	fmt.Printf("User after update: updated_at = %v\n", user.UpdatedAt)

	fmt.Println("\nSoft deleting user...")
	err := client.User.DeleteOne(user).Exec(ctx)
	if err != nil {
		log.Printf("Delete error: %v", err)
	}

	fmt.Println("Soft-deleted user would be filtered by global query interceptor")

	newUser, _ := client.User.Create().
		SetEmail("bob@example.com").
		SetName("Bob").
		SetStatus("pending").
		Save(ctx)

	fmt.Printf("\nUser created: %s (status: %s)\n", newUser.Name, newUser.Status)
	fmt.Println("Template overrides would add: MarkAsActive(), MarkAsBanned() mutation helpers")

	post, _ := client.Post.Create().
		SetTitle("Mutation Demo").
		SetContent("Testing mutation helpers").
		SetAuthorID(newUser.ID).
		Save(ctx)

	fmt.Printf("\nPost created: %s\n", post.Title)
	fmt.Println("Template overrides would add: Publish(), IncrementViewCount(), AddTag() mutation helpers")
}

func explainTemplateOverrides() {
	fmt.Println("\n--- 4. Template Overrides (WORKING in v0.14.6!) ---")
	fmt.Println("Template overrides add custom methods to generated Query/Mutation builders.")
	fmt.Println("Implementation: ent/extension/templates/builder/query.tmpl (via TemplateExtension)")
	fmt.Println("Registration: entc.Extensions(extension.Extensions()...) with TemplateExtension")
	fmt.Println()
	fmt.Println("Custom Query methods generated by template override:")
	fmt.Println("  user.Query().Active()           // filters by status=active + not deleted")
	fmt.Println("  user.Query().Search(\"alice\")    // searches name field")
	fmt.Println("  user.Query().Paginate(1, 10)    // pagination")
	fmt.Println("  user.Query().WithSoftDelete()   // includes soft-deleted records")
	fmt.Println("  post.Query().WithSoftDelete()   // includes soft-deleted records")
	fmt.Println("  comment.Query().Paginate(1, 5)  // pagination (no name/status)")
	fmt.Println("  comment.Query().WithSoftDelete() // includes soft-deleted records")
	fmt.Println()
	fmt.Println("These methods are generated by ent/extension/templates/builder/query.tmpl")
	fmt.Println("and registered via TemplateExtension in ent/extension/template_extension.go")
}

func explainExtensions() {
	fmt.Println("\n--- 5. entc.Extensions (Full Plugins) ---")
	fmt.Println("Two example extensions in ent/extension/:")
	fmt.Println()
	fmt.Println("1. AnnotationExtension:")
	fmt.Println("   - Reads annotations from schemas/fields/edges")
	fmt.Println("   - Generates additional files (DTOs, SQL triggers)")
	fmt.Println("   - Runs after graph is built")
	fmt.Println()
	fmt.Println("2. GraphExtension:")
	fmt.Println("   - Modifies the graph BEFORE template execution")
	fmt.Println("   - Auto-adds 'version' field for optimistic locking")
	fmt.Println("   - Auto-adds 'tenant_id' field for multi-tenancy (if annotated)")
	fmt.Println("   - Generates model summary")
	fmt.Println()
	fmt.Println("Registration in ent/generate.go:")
	fmt.Println("  entc.Extensions(extension.Extensions()...)")
}
