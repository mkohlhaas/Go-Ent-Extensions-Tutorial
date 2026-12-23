//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --feature sql/upsert,sql/modifier,intercept,entql ../../ent/schema

package main

import (
	"fmt"
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"ent-extensions-tutorial/ent/extension"
)

func main() {
	fmt.Println("Starting Ent codegen with extensions...")
	
	opts := []entc.Option{
		entc.Extensions(extension.Extensions()...),
		entc.FeatureNames("sql/upsert", "sql/modifier", "intercept", "entql"),
	}
	
	if err := entc.Generate("../../ent/schema", &gen.Config{
		Target:  "../../ent",
		Package: "ent-extensions-tutorial/ent",
	}, opts...); err != nil {
		panic(err)
	}
	
	fmt.Println("Ent codegen completed!")
}
