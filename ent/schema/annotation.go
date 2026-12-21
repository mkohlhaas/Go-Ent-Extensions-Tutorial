package schema

import (
	"maps"

	"entgo.io/ent/schema"
)

// SimpleAnnotation implements schema.Annotation for simple key-value metadata.
type SimpleAnnotation map[string]any

func (s SimpleAnnotation) Name() string {
	return "SimpleAnnotation"
}

func (s SimpleAnnotation) Merge(other schema.Annotation) schema.Annotation {
	if o, ok := other.(SimpleAnnotation); ok {
		merged := make(SimpleAnnotation)
		maps.Copy(merged, s)
		maps.Copy(merged, o)
		return merged
	}
	return s
}
