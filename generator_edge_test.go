package main

import "testing"

func TestZeroSeedStillGenerates(t *testing.T) {
	generator, err := NewGenerator(testSchema(), 0)
	if err != nil {
		t.Fatal(err)
	}
	records, err := generator.Generate(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records", len(records))
	}
}

func TestGenerateRejectsZeroCount(t *testing.T) {
	generator, err := NewGenerator(testSchema(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := generator.Generate(0); err == nil {
		t.Fatal("expected count error")
	}
}

func TestParseArgsAcceptsEqualsForm(t *testing.T) {
	opts, err := parseArgs([]string{"--count=4", "--seed=7", "schema.json"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.Count != 4 || opts.Seed != 7 || opts.SchemaPath != "schema.json" {
		t.Fatalf("unexpected options: %+v", opts)
	}
}
