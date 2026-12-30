package main

import "testing"

func TestRequireDevDatabase(t *testing.T) {
	const devDSN = "postgresql://u:p@localhost:5430/dev_x?sslmode=disable"
	for name, tc := range map[string]struct {
		dsn, appEnv, devDB string
		ok                 bool
	}{
		"dev":                  {devDSN, "development", "dev_x", true},
		"production env":       {devDSN, "production", "dev_x", false},
		"remote host":          {"postgresql://u:p@db.example.com/dev_x", "development", "dev_x", false},
		"remote fallback host": {"postgresql://u:p@localhost,db.example.com/dev_x", "development", "dev_x", false},
		"another database":     {"postgresql://u:p@localhost:5430/simpletracker", "development", "dev_x", false},
		"outside bin/dev":      {devDSN, "development", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("DEV_DB_NAME", tc.devDB)
			if err := requireDevDatabase(tc.dsn); (err == nil) != tc.ok {
				t.Errorf("got %v", err)
			}
		})
	}
}
