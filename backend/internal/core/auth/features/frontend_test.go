package features

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the frontend's generated feature keys")

const frontendKeysFile = "../../../../../frontend/src/composables/auth/featureKeys.gen.ts"

func renderFrontendKeys() string {
	var b strings.Builder
	b.WriteString("// Code generated from backend/internal/core/auth/features. DO NOT EDIT.\n")
	b.WriteString("// Regenerate: cd backend && go test ./internal/core/auth/features -run TestFrontendFeatureKeys -update\n\n")
	b.WriteString("export const FEATURE_KEYS = [\n")
	for _, f := range All {
		fmt.Fprintf(&b, "    %q,\n", f.Key)
	}
	b.WriteString("] as const;\n\n")
	b.WriteString("export type FeatureKey = (typeof FEATURE_KEYS)[number];\n")
	return b.String()
}

// The SPA's FeatureKey must match All; this keeps the checked-in copy in step.
func TestFrontendFeatureKeys(t *testing.T) {
	want := renderFrontendKeys()
	path := filepath.FromSlash(frontendKeysFile)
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
		t.Fatalf("%s is out of date with features.All; rerun with -update:\n--- want\n%s", frontendKeysFile, want)
	}
}
