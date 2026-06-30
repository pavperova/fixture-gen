package main

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

type Schema struct {
	Fields []Field `json:"fields"`
}

type Field struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Min    *int     `json:"min,omitempty"`
	Max    *int     `json:"max,omitempty"`
	Values []string `json:"values,omitempty"`
}

type Generator struct {
	schema Schema
	rng    *rand.Rand
}

func NewGenerator(schema Schema, seed int64) (*Generator, error) {
	if err := validateSchema(schema); err != nil {
		return nil, err
	}
	return &Generator{
		schema: schema,
		rng:    rand.New(rand.NewSource(seed)),
	}, nil
}

func validateSchema(schema Schema) error {
	if len(schema.Fields) == 0 {
		return errors.New("schema must contain at least one field")
	}
	seen := make(map[string]bool, len(schema.Fields))
	for i, field := range schema.Fields {
		name := strings.TrimSpace(field.Name)
		if name == "" {
			return fmt.Errorf("field %d: name is required", i)
		}
		if seen[name] {
			return fmt.Errorf("field %q: duplicate name", name)
		}
		seen[name] = true
		switch field.Type {
		case "string", "bool":
		case "int":
			if field.Min != nil && field.Max != nil && *field.Min > *field.Max {
				return fmt.Errorf("field %q: min must not exceed max", name)
			}
		case "enum":
			if len(field.Values) == 0 {
				return fmt.Errorf("field %q: enum needs at least one value", name)
			}
			for _, value := range field.Values {
				if strings.TrimSpace(value) == "" {
					return fmt.Errorf("field %q: enum values must be non-empty", name)
				}
			}
		default:
			return fmt.Errorf("field %q: unsupported type %q", name, field.Type)
		}
	}
	return nil
}

func (g *Generator) Generate(count int) ([]map[string]any, error) {
	if count < 1 {
		return nil, errors.New("count must be positive")
	}
	records := make([]map[string]any, count)
	for i := 0; i < count; i++ {
		record := make(map[string]any, len(g.schema.Fields))
		for _, field := range g.schema.Fields {
			record[field.Name] = g.value(field)
		}
		records[i] = record
	}
	return records, nil
}

func (g *Generator) value(field Field) any {
	switch field.Type {
	case "string":
		return g.stringValue(field)
	case "int":
		min, max := intBounds(field)
		return min + g.rng.Intn(max-min+1)
	case "bool":
		return g.rng.Intn(2) == 1
	case "enum":
		return field.Values[g.rng.Intn(len(field.Values))]
	default:
		return nil
	}
}

func (g *Generator) stringValue(field Field) string {
	base := strings.ToLower(strings.ReplaceAll(field.Name, "_", "-"))
	if base == "" {
		base = "value"
	}
	return fmt.Sprintf("%s-%04d", base, g.rng.Intn(10000))
}

func intBounds(field Field) (int, int) {
	min := 0
	if field.Min != nil {
		min = *field.Min
	}
	max := 100
	if field.Max != nil {
		max = *field.Max
	}
	return min, max
}
