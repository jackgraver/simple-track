package database

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAfterCommit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		want   bool
	}{{"commit", http.StatusOK, true}, {"rollback", http.StatusBadRequest, false}} {
		t.Run(tc.name, func(t *testing.T) {
			db := sqliteDB(t)
			ran, committed := false, false
			serveOne(t, db, func(c *gin.Context) {
				AfterCommit(c.Request.Context(), func() {
					ran = true
					committed = countNotes(t, db) == 1
				})
				if err := insertNote(c); err != nil {
					t.Fatal(err)
				}
				if ran {
					t.Error("ran before the request ended")
				}
				c.JSON(tc.status, gin.H{})
			})
			if ran != tc.want || committed != tc.want {
				t.Fatalf("ran %v with the row committed %v, want %v", ran, committed, tc.want)
			}
		})
	}
}
