package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestQuadRenderers(t *testing.T) {
	tests := []struct {
		name string
		draw func(int, int) string
		want string
	}{
		{name: "quadA", draw: quadA, want: "o--o\n|  |\no--o\n"},
		{name: "quadB", draw: quadB, want: "/**\\\n*  *\n\\**/\n"},
		{name: "quadC", draw: quadC, want: "ABBA\nB  B\nCCBC\n"},
		{name: "quadD", draw: quadD, want: "ACAC\nB  B\nABAC\n"},
		{name: "quadE", draw: quadE, want: "ACCC\nB  B\nCCCA\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.draw(4, 3)
			if got != test.want {
				t.Fatalf("%s(4, 3) = %q, want %q", test.name, got, test.want)
			}
		})
	}
}

func TestRenderQuadRejectsNonPositiveDimensions(t *testing.T) {
	if quadA(0, 3) != "" || quadB(3, -1) != "" {
		t.Fatal("quad renderers should return an empty string for non-positive dimensions")
	}
}

func TestIdentifyEachQuad(t *testing.T) {
	tests := []struct {
		name string
		draw func(int, int) string
		want string
	}{
		{name: "quadA", draw: quadA, want: "[quadA] [4] [3]"},
		{name: "quadB", draw: quadB, want: "[quadB] [4] [3]"},
		{name: "quadC", draw: quadC, want: "[quadC] [4] [3]"},
		{name: "quadD", draw: quadD, want: "[quadD] [4] [3]"},
		{name: "quadE", draw: quadE, want: "[quadE] [4] [3]"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := identify(test.draw(4, 3))
			if len(got) != 1 || got[0] != test.want {
				t.Fatalf("identify() = %v, want [%q]", got, test.want)
			}
		})
	}
}

func TestIdentifyAcceptsCRLFAndMissingFinalNewline(t *testing.T) {
	input := strings.TrimSuffix(strings.ReplaceAll(quadA(3, 2), "\n", "\r\n"), "\r\n")
	got := identify(input)
	if len(got) != 1 || got[0] != "[quadA] [3] [2]" {
		t.Fatalf("identify() = %v", got)
	}
}

func TestIdentifyRejectsInvalidAndRaggedInput(t *testing.T) {
	for _, input := range []string{"", "   ", "abc\nxy\n", "o-x\n| |\no-x\n"} {
		if got := identify(input); len(got) != 0 {
			t.Errorf("identify(%q) = %v, want no matches", input, got)
		}
	}
}

func TestDegenerateShapesCanHaveMultipleMatches(t *testing.T) {
	got := identify(quadC(1, 1))
	want := []string{"[quadC] [1] [1]", "[quadD] [1] [1]", "[quadE] [1] [1]"}
	if len(got) != len(want) {
		t.Fatalf("identify() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("identify() = %v, want %v", got, want)
		}
	}
}

func TestRunPrintsMatchesAndNoMatchMessage(t *testing.T) {
	var output bytes.Buffer
	if err := run(strings.NewReader(quadA(3, 2)), &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "[quadA] [3] [2]\n" {
		t.Fatalf("output = %q", output.String())
	}

	output.Reset()
	if err := run(strings.NewReader("not a quad\n"), &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "Not a quad function\n" {
		t.Fatalf("output = %q", output.String())
	}
}
