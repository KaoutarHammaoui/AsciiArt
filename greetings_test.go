package main

import (
    "testing"
    "strings"
)

func TestApplyingFontSafe(t *testing.T) {
    got := ApplyingFont("A")

    if got == "" {
        t.Fatal("output is empty")
    }

    lines := strings.Split(got, "\n")

    // collect only non-empty lines
    var content []string
    for _, l := range lines {
        if l != "" {
            content = append(content, l)
        }
    }

    if len(content) != 8 {
        t.Fatalf("expected 8 content lines, got %d", len(content))
    }

    width := len(content[0])
    for i, l := range content {
        if len(l) != width {
            t.Fatalf(
                "line %d has width %d, want %d",
                i, len(l), width,
            )
        }
    }
}
