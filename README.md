# Quad Checker

A Go exercise for identifying and validating rectangular text patterns produced by Quad-style programs.

## Overview
The repository includes Go source code, a Go module, and reference/output directories for the Quad variants. The exercise focuses on comparing program output with expected patterns and reporting matching candidates.

## Requirements
- Go installed. The module declares its Go version in go.mod.

    go version

## Run
From the repository root:

    go run .

Review the program's input and output expectations in the source before supplying test data.

## Quality checks
    go test ./...
    go vet ./...

## Concepts practised
- String processing and comparison
- Input/output handling
- Functions and package organisation
- Validation against expected output
- Command-line program development

## Author
Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)