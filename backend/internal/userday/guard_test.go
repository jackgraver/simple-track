package userday_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Deriving a day from the clock directly, or in the server's zone, ignores the user's zone or the
// 4 a.m. start.
var ownDayRules = regexp.MustCompile(`clock\.DayAt\(|\bServerMidnight\(|DayOf\(clock\.Now\(\)|` +
	`clock\.Now\(\)\.(Date|Year|YearDay|Month|Day|Weekday|Hour|Format|Truncate|AddDate|In)\(|time\.Local\b`)

// Paths that may, and why.
var ownDayAllowed = map[string]string{
	"internal/clock/":                            "defines the day",
	"internal/userday/":                          "defines the user's day",
	"internal/e2e/":                              "fixed clock and seed data",
	"cmd/":                                       "no signed-in user",
	"internal/core/auth/accounts/":               "the current year bounds a birth year",
	"internal/core/media/service.go":             "plain calendar dates the user picks",
	"internal/core/money/contribution_types.go":  "plain calendar dates the user picks",
	"internal/core/progress/models/models.go":    "the user's day from settings already loaded",
	"internal/core/progress/service/settings.go": "the server's zone is the default setting",
	"internal/core/workout/weight/import.go":     "scale timestamps without a zone",
	// TODO(simple-track-142.6): drop with diet's date columns.
	"internal/core/progress/facts/raw.go":       "diet days are stored at the server's midnight",
	"internal/core/progress/service/changes.go": "diet plans are stored at the server's midnight",
}

func TestDaysComeFromUserday(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(path, "testutil") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for allowed := range ownDayAllowed {
			if strings.HasPrefix(rel, allowed) {
				return nil
			}
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			if m := ownDayRules.FindString(line); m != "" {
				t.Errorf("%s:%d uses %s; get days from userday (or add the file to ownDayAllowed with a reason)", rel, i+1, m)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
