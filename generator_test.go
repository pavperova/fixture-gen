package main

import (
	"reflect"
	"testing"
)

func intPtr(value int) *int {
	return &value
}

func testSchema() Schema {
	return Schema{Fields: []Field{
		{Name: "hook", Type: "enum", Values: []string{"pre-commit", "pre-push", "commit-msg"}},
		{Name: "exit_code", Type: "int", Min: intPtr(0), Max: intPtr(2)},
		{Name: "enabled", Type: "bool"},
		{Name: "label", Type: "string"},
	}}
}

func TestGenerateIsDeterministic(t *testing.T) {
	first, err := NewGenerator(testSchema(), 9)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewGenerator(testSchema(), 9)
	if err != nil {
		t.Fatal(err)
	}
	a, err := first.Generate(6)
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.Generate(6)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("same seed produced different records:\n%v\n%v", a, b)
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	first, _ := NewGenerator(testSchema(), 1)
	second, _ := NewGenerator(testSchema(), 2)
	a, _ := first.Generate(12)
	b, _ := second.Generate(12)
	if reflect.DeepEqual(a, b) {
		t.Fatal("different seeds produced identical records")
	}
}

func TestIntegerBounds(t *testing.T) {
	generator, err := NewGenerator(testSchema(), 3)
	if err != nil {
		t.Fatal(err)
	}
	records, err := generator.Generate(50)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		value, ok := record["exit_code"].(int)
		if !ok {
			t.Fatalf("exit_code is %T", record["exit_code"])
		}
		if value < 0 || value > 2 {
			t.Fatalf("exit_code out of bounds: %d", value)
		}
	}
}

func TestSchemaValidation(t *testing.T) {
	cases := []struct {
		name   string
		schema Schema
	}{
		{"empty fields", Schema{}},
		{"missing name", Schema{Fields: []Field{{Type: "string"}}}},
		{"duplicate name", Schema{Fields: []Field{{Name: "hook", Type: "string"}, {Name: "hook", Type: "bool"}}}},
		{"bad type", Schema{Fields: []Field{{Name: "hook", Type: "float"}}}},
		{"bad enum", Schema{Fields: []Field{{Name: "hook", Type: "enum"}}}},
		{"bad bounds", Schema{Fields: []Field{{Name: "n", Type: "int", Min: intPtr(4), Max: intPtr(2)}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewGenerator(tc.schema, 1); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"schema.json", "--count", "20", "--seed", "9", "--pretty"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.SchemaPath != "schema.json" || opts.Count != 20 || opts.Seed != 9 || !opts.Pretty {
		t.Fatalf("unexpected options: %+v", opts)
	}
}

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	if _, err := parseArgs([]string{"--wat"}); err == nil {
		t.Fatal("expected error")
	}
}
