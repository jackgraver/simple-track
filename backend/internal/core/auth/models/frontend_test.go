package models

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the frontend's generated profile colours")

const frontendColoursFile = "../../../../../frontend/src/pages/settings/account/profileColours.gen.ts"

func renderFrontendColours() string {
	var b strings.Builder
	b.WriteString("// Code generated from backend/internal/core/auth/models. DO NOT EDIT.\n")
	b.WriteString("// Regenerate: cd backend && go test ./internal/core/auth/models -run TestFrontendProfileColours -update\n\n")
	b.WriteString("/* eslint-disable no-restricted-syntax -- profile colours are user data (#rrggbb), not styles */\n")
	b.WriteString("export const PROFILE_COLOURS = [\n")
	for _, c := range ProfileColours {
		fmt.Fprintf(&b, "    { name: %q, value: %q },\n", c.Name, c.Hex)
	}
	b.WriteString("] as const;\n")
	return b.String()
}

func TestFrontendProfileColours(t *testing.T) {
	want := renderFrontendColours()
	path := filepath.FromSlash(frontendColoursFile)
	if *update {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if string(got) != want {
		t.Fatalf("%s is out of date with ProfileColours; rerun with -update:\n--- want\n%s", frontendColoursFile, want)
	}
}
