package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type options struct {
	SchemaPath string
	Count      int
	Seed       int64
	Pretty     bool
	Help       bool
}

func parseArgs(args []string) (options, error) {
	opts := options{Count: 1}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opts.Help = true
		case arg == "--pretty" || arg == "-pretty":
			opts.Pretty = true
		case arg == "--count" || arg == "-count":
			if i+1 >= len(args) {
				return opts, errors.New("--count needs a value")
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil {
				return opts, fmt.Errorf("invalid count %q", args[i])
			}
			opts.Count = value
		case strings.HasPrefix(arg, "--count="):
			value, err := strconv.Atoi(strings.TrimPrefix(arg, "--count="))
			if err != nil {
				return opts, fmt.Errorf("invalid count %q", arg)
			}
			opts.Count = value
		case arg == "--seed" || arg == "-seed":
			if i+1 >= len(args) {
				return opts, errors.New("--seed needs a value")
			}
			i++
			value, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil {
				return opts, fmt.Errorf("invalid seed %q", args[i])
			}
			opts.Seed = value
		case strings.HasPrefix(arg, "--seed="):
			value, err := strconv.ParseInt(strings.TrimPrefix(arg, "--seed="), 10, 64)
			if err != nil {
				return opts, fmt.Errorf("invalid seed %q", arg)
			}
			opts.Seed = value
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if opts.Help {
		return opts, nil
	}
	if len(positional) != 1 {
		return opts, errors.New("exactly one schema path is required")
	}
	opts.SchemaPath = positional[0]
	if opts.Count < 1 {
		return opts, errors.New("count must be positive")
	}
	return opts, nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "fixgen: %v\n", err)
		usage()
		os.Exit(2)
	}
	if opts.Help {
		usage()
		return
	}
	data, err := os.ReadFile(opts.SchemaPath)
	if err != nil {
		fail(err)
	}
	var schema Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		fail(fmt.Errorf("read schema: %w", err))
	}
	generator, err := NewGenerator(schema, opts.Seed)
	if err != nil {
		fail(err)
	}
	records, err := generator.Generate(opts.Count)
	if err != nil {
		fail(err)
	}
	encoder := json.NewEncoder(os.Stdout)
	if opts.Pretty {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(records); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "fixgen: %v\n", err)
	os.Exit(2)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: fixgen schema.json [--count N] [--seed N] [--pretty]")
}
