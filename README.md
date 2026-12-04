# Quad Checker

A Go command-line program that reads a rectangular text pattern from standard input and identifies which of the five Quad generators could have produced it.

## Features

- Implements the QuadA–QuadE pattern generators.
- Uses one shared renderer to keep border and corner handling consistent.
- Reads patterns from standard input.
- Supports Unix and Windows line endings and input with or without a final newline.
- Reports every matching generator, including ambiguous one-cell patterns.
- Includes unit tests and GitHub Actions CI.

## Requirements

- Go 1.22 or later.
- No third-party dependencies.

## Run

Pipe a generated pattern into the checker:

```bash
go run . <<'EOF'
o---o
|   |
o---o
EOF
```

Expected output:

```text
[quadA] [5] [3]
```

You can also redirect a file:

```bash
go run . < pattern.txt
```

When no generator matches, the program prints:

```text
Not a quad function
```

## Pattern variants

- **QuadA:** `o`, `-`, and `|` borders.
- **QuadB:** slash/backslash corners and `*` borders.
- **QuadC:** `A` top corners, `C` bottom corners, and `B` borders.
- **QuadD:** `A` left corners, `C` right corners, and `B` borders.
- **QuadE:** `A` on the top-left and bottom-right, `C` on the other corners, and `B` borders.

Small degenerate shapes can match more than one variant because their visible output is identical. The checker reports all valid matches.

## Development

```bash
gofmt -w .
go vet ./...
go test -race ./...
go build ./...
```

Tests cover each renderer, shape identification, line-ending normalisation, invalid input, ambiguous degenerate shapes, and CLI output.

## Author

Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)
