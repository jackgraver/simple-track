package media

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/media/lookup"
	"be-simpletracker/internal/database"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestLookupDetailsAsksTheCatalogFirst(t *testing.T) {
	recent, old := time.Hour, catalogMaxAge+time.Hour
	for _, tc := range []struct {
		name      string
		age       *time.Duration // of the catalog entry; nil means there is none
		down      bool
		refresh   bool
		want      string
		wantCalls int
	}{
		{name: "recent entry", age: &recent, want: "Catalog", wantCalls: 0},
		{name: "recent entry, refresh", age: &recent, refresh: true, want: "Source", wantCalls: 1},
		{name: "recent entry, refresh, source down", age: &recent, refresh: true, down: true, wantCalls: 1},
		{name: "old entry", age: &old, want: "Source", wantCalls: 1},
		{name: "old entry, source down", age: &old, down: true, want: "Catalog", wantCalls: 1},
		{name: "no entry", want: "Source", wantCalls: 1},
		{name: "no entry, source down", down: true, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
			if err != nil {
				t.Fatal(err)
			}
			if err := db.AutoMigrate(&MediaItem{}); err != nil {
				t.Fatal(err)
			}
			if tc.age != nil {
				at := clock.Now().Add(-*tc.age)
				item := MediaItem{Type: "album", Title: "Catalog", Source: "itunes", ExternalID: "7", FetchedAt: &at}
				item.CreatedBy = 1
				if err := db.Create(&item).Error; err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				if tc.down {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				io.WriteString(w, `{"results":[{"collectionId":7,"collectionName":"Source"}]}`)
			}))
			defer source.Close()
			cfg := lookup.DefaultConfig()
			cfg.ITunesBase = source.URL

			got, err := LookupDetails(database.WithDB(context.Background(), db), lookup.NewService(cfg), "itunes", "7", tc.refresh)
			if tc.want == "" {
				if !errors.Is(err, lookup.ErrUpstream) {
					t.Fatalf("got %+v, %v; want ErrUpstream", got, err)
				}
			} else if err != nil || got.Title != tc.want {
				t.Fatalf("got %+v, %v; want %s", got, err, tc.want)
			}
			if calls != tc.wantCalls {
				t.Errorf("%d calls to the source, want %d", calls, tc.wantCalls)
			}
		})
	}
}
