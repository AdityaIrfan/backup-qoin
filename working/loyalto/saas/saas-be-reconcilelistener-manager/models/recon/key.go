package recon

import "go.mongodb.org/mongo-driver/bson/primitive"

type key struct {
	Source    string
	Field     string
	Condition primitive.A
	To        *key
}

func add(b *key, source, field string, condition primitive.A) *key {
	if b == nil {
		return &key{
			Source:    source,
			Field:     field,
			Condition: condition,
		}
	}

	b.To = add(b.To, source, field, condition)
	return b
}
