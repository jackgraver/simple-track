package sharing

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the frontend's generated sharing parts")

const frontendPartsFile = "../../../frontend/src/api/sharing/parts.gen.ts"

func renderFrontendParts() string {
	var b strings.Builder
	b.WriteString("// Code generated from backend/internal/sharing. DO NOT EDIT.\n")
	b.WriteString("// Regenerate: cd backend && go test ./internal/sharing -run TestFrontendParts -update\n\n")
	b.WriteString("import type { FeatureKey } from \"~/composables/auth/features\";\n\n")
	b.WriteString("export const SHARING_NODES = [\n")
	for _, p := range All {
		fmt.Fprintf(&b, "    %q,\n", p.Node)
	}
	b.WriteString("] as const;\n\n")
	b.WriteString("export type SharingNode = (typeof SHARING_NODES)[number];\n\n")
	b.WriteString("/** A module has a feature unless it is core; its parts never do. */\n")
	b.WriteString("export interface SharingPart {\n    node: SharingNode;\n    label: string;\n    feature?: FeatureKey;\n}\n\n")
	b.WriteString("/** sharing.All: each module before its parts, in display order. */\n")
	b.WriteString("export const SHARING_PARTS: SharingPart[] = [\n")
	for _, p := range All {
		if p.Feature != "" {
			fmt.Fprintf(&b, "    { node: %q, label: %q, feature: %q },\n", p.Node, p.Label, p.Feature)
		} else {
			fmt.Fprintf(&b, "    { node: %q, label: %q },\n", p.Node, p.Label)
		}
	}
	b.WriteString("];\n")
	return b.String()
}

// The SPA's list of shareable parts must match All; this keeps the checked-in copy in step.
func TestFrontendParts(t *testing.T) {
	want := renderFrontendParts()
	path := filepath.FromSlash(frontendPartsFile)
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
		t.Fatalf("%s is out of date with sharing.All; rerun with -update:\n--- want\n%s", frontendPartsFile, want)
	}
}
