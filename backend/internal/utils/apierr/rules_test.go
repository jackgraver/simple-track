package apierr

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// A 500 never carries the raw error (SQL, constraint and policy names). Use
// apierr.Internal, which logs it and answers a fixed message.
var rawInternalError = regexp.MustCompile(`(StatusInternalServerError|[^0-9]500)[^\n]*\.Error\(\)`)

// Sites that predate the rule, as a count per file. Lanes move their handlers to apierr and lower
// or delete their entries; a file may go below its count, never above.
var rawInternalErrorAllowed = map[string]int{}

// A 4xx answers with err.Error() only when err is provably one of our own sentinels or parse
// errors. Anything else (bind errors name Go structs and fields; gorm and Postgres errors name
// tables and constraints) gets a fixed message or goes through apierr.Internal.
var raw4xxError = regexp.MustCompile(`(apierr\.(BadRequest|NotFound|Conflict|Unauthorized|Forbidden)\(c, |gin\.H\{"error": )[^\n]*\.Error\(\)`)

// Reviewed sites that pass our own messages through, as a count per file. A file may go below its
// count, never above.
var raw4xxErrorAllowed = map[string]int{
	"internal/core/auth/controller/account_route.go":       1,
	"internal/core/auth/controller/auth_route.go":          3,
	"internal/core/diet/controller/diet_log_route.go":      2,
	"internal/core/diet/controller/diet_plan_route.go":     1,
	"internal/core/diet/controller/meal_route.go":          4,
	"internal/core/media/controller/media_route.go":        3,
	"internal/core/tracking/grocery/routes.go":             2,
	"internal/core/tracking/water/routes.go":               2,
	"internal/core/tracking/weight/routes.go":              1,
	"internal/core/workout/controller/exercises_route.go":  1,
	"internal/core/workout/controller/workoutlog_route.go": 1,
	"internal/utils/offset_middleware.go":                  1,
}

// A request body that fails to bind is always answered with a fixed message.
var rawBindError = regexp.MustCompile(`ShouldBind[A-Za-z]*\([^\n]*err != nil \{\n[^\n]*\.Error\(\)`)

func TestNoRawErrorsIn500s(t *testing.T) {
	checkRawErrors(t, rawInternalError, rawInternalErrorAllowed, "500 response(s) with a raw err.Error(); use apierr.Internal")
}

func TestNoRawErrorsIn4xx(t *testing.T) {
	checkRawErrors(t, raw4xxError, raw4xxErrorAllowed, "4xx response(s) with err.Error(); send a fixed message, or map the error like workout/controller/errors.go")
}

func TestNoRawBindErrors(t *testing.T) {
	checkRawErrors(t, rawBindError, map[string]int{}, "bind error(s) sent to the client; answer \"Invalid request body\"")
}

func checkRawErrors(t *testing.T, pattern *regexp.Regexp, allowed map[string]int, what string) {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	sites := map[string][]string{}
	checked := 0
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if !strings.HasPrefix(rel, "internal/core/") && !strings.HasPrefix(rel, "internal/utils/") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		checked++
		for _, loc := range pattern.FindAllIndex(src, -1) {
			line := 1 + strings.Count(string(src[:loc[0]]), "\n")
			sites[rel] = append(sites[rel], rel+":"+strconv.Itoa(line))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 50 {
		t.Fatalf("only %d files checked; did the layout move?", checked)
	}
	files := make([]string, 0, len(sites))
	for f := range sites {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		if got, max := len(sites[f]), allowed[f]; got > max {
			t.Errorf("%d new %s (allowlist has %d for %s):\n\t%s",
				got-max, what, max, f, strings.Join(sites[f], "\n\t"))
		}
	}
}

func TestRaw4xxErrorPattern(t *testing.T) {
	for src, want := range map[string]bool{
		`apierr.BadRequest(c, err.Error())`:                          true,
		`apierr.Conflict(c, "x: "+err.Error())`:                      true,
		`c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})`: true,
		`apierr.BadRequest(c, "Invalid request body")`:               false,
		`apierr.BadRequest(c, invalid.Message)`:                      false,
	} {
		if got := raw4xxError.MatchString(src); got != want {
			t.Errorf("%s: match %v, want %v", src, got, want)
		}
	}
	bind := "if err := c.ShouldBindJSON(&req); err != nil {\n\t\tapierr.BadRequest(c, err.Error())"
	if !rawBindError.MatchString(bind) {
		t.Errorf("bind pattern misses %q", bind)
	}
}

func TestRawInternalErrorPattern(t *testing.T) {
	for src, want := range map[string]bool{
		`c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})`:      true,
		`c.JSON(500, gin.H{"error": "x: " + err.Error()})`:                         true,
		`c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})`:               false,
		`apierr.Internal(c, err)`:                                                  false,
		`c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})`: false,
	} {
		if got := rawInternalError.MatchString(src); got != want {
			t.Errorf("%s: match %v, want %v", src, got, want)
		}
	}
}
