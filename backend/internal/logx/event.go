package logx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// Event is one request's wide log line: middleware and handlers add attributes and steps as the
// request runs, and the access logger emits it once at the end. All methods are safe on a nil
// *Event (no request on the context, e.g. tools and tests) and from several goroutines.
type Event struct {
	mu sync.Mutex

	requestID string
	userID    uint
	username  string
	isAdmin   bool
	hasUser   bool

	attrs []slog.Attr
	steps []string
	db    DBStats
	calls []dbCall        // every statement in order, capped at maxCalls
	reps  map[string]*rep // by normalized SQL, for repeated-statement (N+1) detection
}

// dbCall is one statement a request ran; n is its position in the request (1-based).
type dbCall struct {
	N    int     `json:"n"`
	SQL  string  `json:"sql"`
	MS   float64 `json:"ms"`
	Rows int64   `json:"rows"`
}

// rep counts one statement shape.
type rep struct {
	SQL   string  `json:"sql"`
	Count int     `json:"count"`
	MS    float64 `json:"ms"`
}

const (
	maxCalls      = 100                   // statements remembered per request (the rest still count in DBStats)
	maxRepShapes  = 50                    // distinct statement shapes tracked per request
	listLimit     = 8                     // entries in db_calls / db_repeated
	repeatMin     = 3                     // a shape run this many times in one request is reported as repeated
	callsMinCount = 5                     // db_calls is attached from this many statements...
	callsMinTime  = 50 * time.Millisecond // ...or this much total query time
)

// DBStats is what the request spent in the database (filled by internal/database).
type DBStats struct {
	Queries     int           // statements run
	Errors      int           // statements that failed (not counting "record not found")
	QueryTime   time.Duration // total time inside statements
	Slowest     time.Duration
	SlowestSQL  string        // the slowest statement's SQL with placeholders, never values
	ConnWait    time.Duration // waiting for a pooled connection when the transaction began
	TxHeld      time.Duration // how long the request held its connection (begin to commit/rollback)
	RowsTouched int64
}

// NewEvent starts an event with a fresh request ID.
func NewEvent() *Event { return &Event{requestID: NewID()} }

// NewID is a random 16-hex-digit request ID. The server always generates its own; an inbound
// X-Request-Id is never trusted.
func NewID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type eventKey struct{}

// WithEvent returns ctx carrying e.
func WithEvent(ctx context.Context, e *Event) context.Context {
	return context.WithValue(ctx, eventKey{}, e)
}

// EventFrom returns the request's event, or nil. A *gin.Context is read through its request.
func EventFrom(ctx context.Context) *Event {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	e, _ := ctx.Value(eventKey{}).(*Event)
	return e
}

// RequestID is the request's ID, or "".
func (e *Event) RequestID() string {
	if e == nil {
		return ""
	}
	return e.requestID
}

// SetUser records who is making the request. AuthMiddleware calls it once the user is known.
func (e *Event) SetUser(id uint, username string, isAdmin bool) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.userID, e.username, e.isAdmin, e.hasUser = id, username, isAdmin, true
	e.mu.Unlock()
}

// Add attaches attributes to the request's access-log line.
func (e *Event) Add(attrs ...slog.Attr) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.attrs = append(e.attrs, attrs...)
	e.mu.Unlock()
}

// Step notes something the request did ("login.ok", "cache.miss"); steps appear in order in the
// access-log line's steps list. Keep them to short fixed names, never user data.
func (e *Event) Step(name string) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.steps = append(e.steps, name)
	e.mu.Unlock()
}

// RecordQuery adds one statement to the request's database stats.
// sql is the statement as run (with placeholders, never values); it is shaped (SQLShape) and
// shortened (SQLForLog) here.
func (e *Event) RecordQuery(sql string, d time.Duration, rows int64, failed bool) {
	if e == nil {
		return
	}
	// The shape is taken on the full statement, before it is shortened for the log, so IN lists
	// of different lengths and long statements group correctly. Done before taking the lock.
	key := SQLShape(sql)
	shown := truncateSQL(key)
	e.mu.Lock()
	e.db.Queries++
	if len(e.calls) < maxCalls {
		e.calls = append(e.calls, dbCall{N: e.db.Queries, SQL: shown, MS: ms(d), Rows: rows})
	}
	r := e.reps[key]
	if r == nil && len(e.reps) < maxRepShapes {
		if e.reps == nil {
			e.reps = map[string]*rep{}
		}
		r = &rep{SQL: shown}
		e.reps[key] = r
	}
	if r != nil {
		r.Count++
		r.MS += ms(d)
	}
	e.db.QueryTime += d
	e.db.RowsTouched += rows
	if failed {
		e.db.Errors++
	}
	if d > e.db.Slowest {
		e.db.Slowest, e.db.SlowestSQL = d, shown
	}
	e.mu.Unlock()
}

// RecordConnWait notes how long beginning the request transaction waited for a pooled connection.
func (e *Event) RecordConnWait(d time.Duration) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.db.ConnWait += d
	e.mu.Unlock()
}

// RecordTxHeld notes how long the request held its connection.
func (e *Event) RecordTxHeld(d time.Duration) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.db.TxHeld += d
	e.mu.Unlock()
}

// DB returns a copy of the database stats so far.
func (e *Event) DB() DBStats {
	if e == nil {
		return DBStats{}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.db
}

// Identity attributes: request_id, and user_id/username/is_admin once known.
func (e *Event) Identity() []slog.Attr {
	if e == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	attrs := []slog.Attr{slog.String("request_id", e.requestID)}
	if e.hasUser {
		attrs = append(attrs, slog.Uint64("user_id", uint64(e.userID)), slog.String("username", e.username), slog.Bool("is_admin", e.isAdmin))
	}
	return attrs
}

// Attrs is everything added with Add, plus steps and the database stats, ready for the
// access-log line.
func (e *Event) Attrs() []slog.Attr {
	if e == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	out := append([]slog.Attr(nil), e.attrs...)
	if len(e.steps) > 0 {
		out = append(out, slog.Any("steps", append([]string(nil), e.steps...)))
	}
	if d := e.db; d.Queries > 0 || d.ConnWait > 0 || d.TxHeld > 0 {
		out = append(out,
			slog.Int("db_queries", d.Queries),
			slog.Float64("db_ms", ms(d.QueryTime)),
			slog.Float64("db_slowest_ms", ms(d.Slowest)),
			slog.Float64("db_conn_wait_ms", ms(d.ConnWait)),
			slog.Float64("db_tx_ms", ms(d.TxHeld)),
		)
		if d.Errors > 0 {
			out = append(out, slog.Int("db_errors", d.Errors))
		}
		if d.SlowestSQL != "" {
			out = append(out, slog.String("db_slowest_sql", d.SlowestSQL))
		}
		// Statements that ran again and again: the N+1 signal. Always attached when present.
		if reps := e.repeated(); len(reps) > 0 {
			out = append(out, slog.Any("db_repeated", reps))
		}
		// The individual statements (the slowest, tagged with their position), only when the
		// request was busy or slow so ordinary lines stay short. LOG_DB_CALLS=always|never overrides.
		if e.wantCalls(d) {
			out = append(out, slog.Any("db_calls", e.slowestCalls()))
		}
	}
	return out
}

// dbCallsMode is LOG_DB_CALLS ("always", "never" or "" for automatic), read once by Setup.
var dbCallsMode atomic.Value // string

func setDBCallsMode(s string) { dbCallsMode.Store(strings.ToLower(strings.TrimSpace(s))) }

func (e *Event) wantCalls(d DBStats) bool {
	mode, _ := dbCallsMode.Load().(string)
	switch mode {
	case "always":
		return len(e.calls) > 0
	case "never":
		return false
	}
	return len(e.calls) > 0 && (d.Queries >= callsMinCount || d.QueryTime >= callsMinTime)
}

// slowestCalls is up to listLimit statements, slowest first. The caller holds e.mu.
func (e *Event) slowestCalls() []dbCall {
	out := append([]dbCall(nil), e.calls...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].MS > out[j].MS })
	if len(out) > listLimit {
		out = out[:listLimit]
	}
	return out
}

// repeated is the statement shapes run repeatMin+ times, most repeated first. The caller holds e.mu.
func (e *Event) repeated() []rep {
	var out []rep
	for _, r := range e.reps {
		if r.Count >= repeatMin {
			out = append(out, *r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].SQL < out[j].SQL
	})
	if len(out) > listLimit {
		out = out[:listLimit]
	}
	return out
}

// placeholderRun matches "$1, $2, $3": an IN list, whose length varies between calls.
var placeholderRun = regexp.MustCompile(`\$\d+(?:\s*,\s*\$\d+)*`)

const maxLoggedSQL = 160

// SQLShape is sql with whitespace collapsed and every placeholder run replaced by "$?", so the
// same statement with a different number of parameters has one shape. Full length.
func SQLShape(sql string) string {
	return placeholderRun.ReplaceAllString(strings.Join(strings.Fields(sql), " "), "$?")
}

// SQLForLog is sql as it appears in log lines: its shape, cut to maxLoggedSQL bytes.
func SQLForLog(sql string) string { return truncateSQL(SQLShape(sql)) }

func truncateSQL(s string) string { return Truncate(s, maxLoggedSQL) }

// Truncate cuts s to at most n bytes plus "...", never splitting a UTF-8 character.
func Truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "..."
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// From returns the default logger carrying the request's ID and user (when ctx has an event), so
// any log line inside a request says who and which request it belongs to.
func From(ctx context.Context) *slog.Logger {
	l := slog.Default()
	if attrs := EventFrom(ctx).Identity(); len(attrs) > 0 {
		args := make([]any, len(attrs))
		for i, a := range attrs {
			args[i] = a
		}
		l = l.With(args...)
	}
	return l
}
