package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func quadA(x, y int) string {
	return renderQuad(x, y, 'o', 'o', 'o', 'o', '-', '|')
}

func quadB(x, y int) string {
	return renderQuad(x, y, '/', '\\', '\\', '/', '*', '*')
}

func quadC(x, y int) string {
	return renderQuad(x, y, 'A', 'A', 'C', 'C', 'B', 'B')
}

func quadD(x, y int) string {
	return renderQuad(x, y, 'A', 'C', 'A', 'C', 'B', 'B')
}

func quadE(x, y int) string {
	return renderQuad(x, y, 'A', 'C', 'C', 'A', 'B', 'B')
}

func renderQuad(x, y int, topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical rune) string {
	if x <= 0 || y <= 0 {
		return ""
	}

	var output strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			switch {
			case row == 1 && col == 1:
				output.WriteRune(topLeft)
			case row == 1 && col == x:
				output.WriteRune(topRight)
			case row == y && col == 1:
				output.WriteRune(bottomLeft)
			case row == y && col == x:
				output.WriteRune(bottomRight)
			case row == 1 || row == y:
				output.WriteRune(horizontal)
			case col == 1 || col == x:
				output.WriteRune(vertical)
			default:
				output.WriteRune(' ')
			}
		}
		output.WriteByte('\n')
	}
	return output.String()
}

func identify(content string) []string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	if content == "" {
		return nil
	}

	lines := strings.Split(content, "\n")
	height := len(lines)
	width := len([]rune(lines[0]))
	if width == 0 {
		return nil
	}
	for _, line := range lines {
		if len([]rune(line)) != width {
			return nil
		}
	}

	matches := make([]string, 0, 5)
	candidates := []struct {
		name string
		draw func(int, int) string
	}{
		{name: "quadA", draw: quadA},
		{name: "quadB", draw: quadB},
		{name: "quadC", draw: quadC},
		{name: "quadD", draw: quadD},
		{name: "quadE", draw: quadE},
	}

	for _, candidate := range candidates {
		expected := strings.TrimSuffix(candidate.draw(width, height), "\n")
		if content == expected {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", candidate.name, width, height))
		}
	}
	return matches
}

func run(input io.Reader, output io.Writer) error {
	content, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	matches := identify(string(content))
	if len(matches) == 0 {
		_, err = fmt.Fprintln(output, "Not a quad function")
		return err
	}
	_, err = fmt.Fprintln(output, strings.Join(matches, " || "))
	return err
}
