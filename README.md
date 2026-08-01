# fixture-gen

A small deterministic fixture generator for git-hook experiments and schema-driven test data. It reads a JSON schema, expands each field with a seeded `math/rand` stream, and prints an array of records.

## Quick start

```sh
go run . schema.json --count 3 --seed 9
```

Sample schema:

```json
{
  "fields": [
    {"name": "hook", "type": "enum", "values": ["pre-commit", "pre-push", "commit-msg"]},
    {"name": "exit_code", "type": "int", "min": 0, "max": 2},
    {"name": "enabled", "type": "bool"}
  ]
}
```

Sample output (seed 9):

```json
[
  {
    "enabled": true,
    "exit_code": 2,
    "hook": "pre-push"
  }
]
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--count` | `1` | Number of records to emit. Must be positive. |
| `--seed` | `0` | Integer seed for the deterministic stream. |
| `--pretty` | `false` | Indent the JSON output. |
| `-h`, `--help` | | Print usage and exit 0. |

Positional argument: path to the schema JSON file. Flags may appear before or after the path.

Exit codes: `0` success, `2` usage or schema error.

## Schema notes

- `fields` must be a non-empty array.
- Supported types: `string`, `int`, `bool`, `enum`.
- `int` uses `min`/`max`; both default to `0`/`100`.
- `enum` requires a non-empty `values` array.
- Field names must be unique.

## Tests

```sh
go test ./...
```

The tests cover argument parsing, schema validation, seeded determinism, and bounds.
