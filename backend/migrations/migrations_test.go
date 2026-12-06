package migrations

import (
	"regexp"
	"testing"

	"be-simpletracker/internal/migrate"
)

// Migration 0010 gives simpletrack_app DML on future tables and sequences through default
// privileges, so later migrations need no GRANT. A table the server must not write gets a REVOKE.
func TestNoGrantsAfterAppRole(t *testing.T) {
	all, err := migrate.Load(FS)
	if err != nil {
		t.Fatal(err)
	}
	grant := regexp.MustCompile(`(?im)^[^-\n]*\bGRANT\b`)
	for _, m := range all {
		if m.Version > 10 && grant.MatchString(m.Up) {
			t.Errorf("%s grants privileges: the app role already gets DML on new tables (0010 default privileges)", m.Filename())
		}
	}
}
