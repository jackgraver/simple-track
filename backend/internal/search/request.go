package search

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// FromRequest reads the picker query parameters every search endpoint shares:
//
//	q        search text (`search` is accepted as an alias); empty = browse (recent/frequent)
//	limit    max rows (text: default 20, max 50; browse: all unless given, max 200)
//	offset   rows to skip
//	exclude  comma-separated IDs to leave out, e.g. "3,17,42"
//
// A malformed limit or offset is an error (respond 400); unparsable exclude entries are ignored.
func FromRequest(c *gin.Context) (Query, error) {
	q := Query{Text: c.Query("q")}
	if strings.TrimSpace(q.Text) == "" {
		q.Text = c.Query("search")
	}
	var err error
	if q.Limit, err = intParam(c, "limit"); err != nil {
		return Query{}, err
	}
	if q.Offset, err = intParam(c, "offset"); err != nil {
		return Query{}, err
	}
	q.Exclude = ParseIDs(c.Query("exclude"))
	return q, nil
}

func intParam(c *gin.Context, key string) (int, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer", key)
	}
	return n, nil
}

// ParseIDs parses a comma-separated ID list ("3, 17,42"); blanks and non-numeric entries are
// skipped.
func ParseIDs(raw string) []uint {
	var out []uint
	for _, part := range strings.Split(raw, ",") {
		if id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 32); err == nil && id > 0 {
			out = append(out, uint(id))
		}
	}
	return out
}
