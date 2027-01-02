package database

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"be-simpletracker/internal/logx"

	"gorm.io/gorm"
)

type qlItem struct {
	ID   uint
	Name string
}

func instrumentedDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := pgDB(t)
	if err := Instrument(db); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&qlItem{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestInstrumentRecordsQueries(t *testing.T) {
	db := instrumentedDB(t)
	ev := logx.NewEvent()
	ctx := logx.WithEvent(context.Background(), ev)
	d := db.WithContext(ctx)

	d.Create(&qlItem{Name: "super-secret-value"})
	var got []qlItem
	d.Where("name = ?", "super-secret-value").Find(&got)
	d.Model(&qlItem{}).Where("id = ?", 1).Update("name", "other-secret")
	d.Exec("DELETE FROM ql_items WHERE name = ?", "other-secret")

	s := ev.DB()
	if s.Queries != 4 {
		t.Fatalf("queries %d, want 4", s.Queries)
	}
	if s.Errors != 0 {
		t.Fatalf("errors %d, want 0", s.Errors)
	}
	if s.QueryTime <= 0 || s.Slowest <= 0 {
		t.Fatalf("no time recorded: %+v", s)
	}
	if strings.Contains(s.SlowestSQL, "secret") {
		t.Fatalf("bound value leaked into SQL: %q", s.SlowestSQL)
	}
}

func TestInstrumentNeverRecordsBoundValues(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	t.Setenv("LOG_DB_QUERIES", "true")
	db2 := instrumentedDB(t)
	db2.Create(&qlItem{Name: "hunter2-value"})
	if !strings.Contains(buf.String(), "db.query") {
		t.Fatalf("LOG_DB_QUERIES=true logged nothing: %s", buf.String())
	}
	if strings.Contains(buf.String(), "hunter2") {
		t.Fatalf("bound value in log: %s", buf.String())
	}
}

func TestInstrumentDoesNotCountSubquery(t *testing.T) {
	db := instrumentedDB(t)
	if err := db.Create(&qlItem{Name: "sub"}).Error; err != nil {
		t.Fatal(err)
	}
	ev := logx.NewEvent()
	d := db.WithContext(logx.WithEvent(context.Background(), ev))

	sub := d.Model(&qlItem{}).Select("1").Where("name = ?", "sub")
	var got []qlItem
	if err := d.Where("EXISTS (?)", sub).Find(&got).Error; err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d rows, want 1", len(got))
	}
	if s := ev.DB(); s.Queries != 1 {
		t.Fatalf("queries %d, want 1", s.Queries)
	}
}

func TestInstrumentErrors(t *testing.T) {
	db := instrumentedDB(t)
	ev := logx.NewEvent()
	d := db.WithContext(logx.WithEvent(context.Background(), ev))

	var it qlItem
	if err := d.First(&it, 999).Error; err != gorm.ErrRecordNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	if s := ev.DB(); s.Queries != 1 || s.Errors != 0 {
		t.Fatalf("not found should count as a query, not an error: %+v", s)
	}
	if err := d.Exec("SELECT * FROM no_such_table").Error; err == nil {
		t.Fatal("want an error")
	}
	if s := ev.DB(); s.Queries != 2 || s.Errors != 1 {
		t.Fatalf("failed statement should count as an error: %+v", s)
	}
}

func TestInstrumentWithoutEvent(t *testing.T) {
	db := instrumentedDB(t)
	if err := db.Create(&qlItem{Name: "x"}).Error; err != nil {
		t.Fatal(err)
	}
}

func TestInstrumentSlowQueryLog(t *testing.T) {
	t.Setenv("DB_SLOW_QUERY", "1ns")
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	db := instrumentedDB(t)
	db.WithContext(logx.WithEvent(context.Background(), logx.NewEvent())).Create(&qlItem{Name: "pw-1234"})
	out := buf.String()
	if !strings.Contains(out, "db.slow_query") || !strings.Contains(out, "level=WARN") {
		t.Fatalf("no slow query warning: %s", out)
	}
	if !strings.Contains(out, "request_id=") || strings.Contains(out, "pw-1234") {
		t.Fatalf("want request_id and no values: %s", out)
	}
}

func TestInstrumentRejectsBadSlowThreshold(t *testing.T) {
	t.Setenv("DB_SLOW_QUERY", "soon")
	if err := Instrument(pgDB(t)); err == nil || !strings.Contains(err.Error(), "DB_SLOW_QUERY") {
		t.Fatalf("got %v", err)
	}
}

func TestRequestRecordsConnWaitAndTxHeld(t *testing.T) {
	db := instrumentedDB(t)
	ev := logx.NewEvent()
	ctx, req := WithTx(logx.WithEvent(context.Background(), ev), db)
	if err := From(ctx).Create(&qlItem{Name: "a"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := req.Commit(); err != nil {
		t.Fatal(err)
	}
	s := ev.DB()
	if s.Queries != 1 || s.TxHeld <= 0 {
		t.Fatalf("want a query and tx held time: %+v", s)
	}
}
