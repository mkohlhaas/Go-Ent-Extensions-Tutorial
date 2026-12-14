package schema

import (
	"entgo.io/ent/schema"
)

// SimpleAnnotation implements schema.Annotation for simple key-value metadata.
type SimpleAnnotation map[string]interface{}

func (s SimpleAnnotation) Name() string {
	return "SimpleAnnotation"
}

func (s SimpleAnnotation) Merge(other schema.Annotation) schema.Annotation {
	if o, ok := other.(SimpleAnnotation); ok {
		merged := make(SimpleAnnotation)
		for k, v := range s {
			merged[k] = v
		}
		for k, v := range o {
			merged[k] = v
		}
		return merged
	}
	return s
}
