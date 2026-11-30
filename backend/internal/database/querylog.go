package database

import (
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"

	"be-simpletracker/internal/logx"

	"gorm.io/gorm"
)

// Statement instrumentation: every gorm statement is timed and added to the request's wide log
// event (logx.Event.RecordQuery). Only the SQL text with its $1 placeholders is ever recorded,
// never bound values.

const (
	maxLoggedSQL      = 160
	defaultSlowQuery  = 200 * time.Millisecond
	queryStartSetting = "logx:query_start"
)

type queryLogger struct {
	slow      time.Duration // DB_SLOW_QUERY
	logAllSQL bool          // LOG_DB_QUERIES=true
}

// Instrument registers the statement timing callbacks on db. DB_SLOW_QUERY (Go duration, default
// 200ms) is the slow-statement warning threshold; LOG_DB_QUERIES=true logs every statement at
// debug level. An invalid DB_SLOW_QUERY is an error.
func Instrument(db *gorm.DB) error {
	slow, err := durationEnv("DB_SLOW_QUERY", defaultSlowQuery)
	if err != nil {
		return err
	}
	ql := &queryLogger{
		slow:      slow,
		logAllSQL: strings.EqualFold(strings.TrimSpace(os.Getenv("LOG_DB_QUERIES")), "true"),
	}
	cb := db.Callback()
	type reg struct {
		name   string
		before func(string, func(*gorm.DB)) error
		after  func(string, func(*gorm.DB)) error
	}
	regs := []reg{
		{"query", cb.Query().Before("gorm:query").Register, cb.Query().After("gorm:query").Register},
		{"create", cb.Create().Before("gorm:create").Register, cb.Create().After("gorm:create").Register},
		{"update", cb.Update().Before("gorm:update").Register, cb.Update().After("gorm:update").Register},
		{"delete", cb.Delete().Before("gorm:delete").Register, cb.Delete().After("gorm:delete").Register},
		{"row", cb.Row().Before("gorm:row").Register, cb.Row().After("gorm:row").Register},
		{"raw", cb.Raw().Before("gorm:raw").Register, cb.Raw().After("gorm:raw").Register},
	}
	for _, r := range regs {
		if err := r.before("logx:before_"+r.name, ql.start); err != nil {
			return err
		}
		if err := r.after("logx:after_"+r.name, ql.finish); err != nil {
			return err
		}
	}
	return nil
}

func (q *queryLogger) start(db *gorm.DB) {
	db.InstanceSet(queryStartSetting, time.Now())
}

func (q *queryLogger) finish(db *gorm.DB) {
	v, ok := db.InstanceGet(queryStartSetting)
	if !ok || db.Statement == nil {
		return
	}
	began, _ := v.(time.Time)
	d := time.Since(began)
	ctx := db.Statement.Context
	if ctx == nil {
		return
	}
	query := compactSQL(db.Statement.SQL.String())
	failed := db.Error != nil && !errors.Is(db.Error, gorm.ErrRecordNotFound)
	logx.EventFrom(ctx).RecordQuery(query, d, db.RowsAffected, failed)

	slow := d >= q.slow
	if !slow && !q.logAllSQL {
		return
	}
	attrs := []any{
		slog.String("event", "db.query"),
		slog.String("sql", query),
		slog.Float64("duration_ms", float64(d.Microseconds())/1000),
		slog.Int64("rows", db.RowsAffected),
	}
	if slow {
		attrs[0] = slog.String("event", "db.slow_query")
		logx.From(ctx).Warn("slow database statement", attrs...)
		return
	}
	logx.From(ctx).Debug("database statement", attrs...)
}

// compactSQL collapses whitespace and truncates to maxLoggedSQL.
func compactSQL(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > maxLoggedSQL {
		cut := maxLoggedSQL
		for cut > 0 && s[cut]&0xC0 == 0x80 { // don't split a UTF-8 rune
			cut--
		}
		s = s[:cut] + "..."
	}
	return s
}
