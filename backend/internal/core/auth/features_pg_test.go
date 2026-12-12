package auth

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"be-simpletracker/internal/core/auth/features"
)

func featureList(t *testing.T, r resp) []string {
	t.Helper()
	raw, ok := r.Body["features"].([]any)
	if !ok {
		t.Fatalf("no features list in %s", r.Raw)
	}
	out := make([]string, len(raw))
	for i, v := range raw {
		out[i] = v.(string)
	}
	return out
}

func allFeatureKeys() []string {
	out := make([]string, len(features.All))
	for i, f := range features.All {
		out[i] = string(f.Key)
	}
	return out
}

func without(list []string, drop string) []string {
	out := []string{}
	for _, v := range list {
		if v != drop {
			out = append(out, v)
		}
	}
	return out
}

func TestFeatures_adminSetsOverrides(t *testing.T) {
	e := newAccountsEnv(t)
	e.seedUser("owner", "owner-password", true)
	bob := e.seedUser("bob", "bob-password-1", false)
	adminCookie := e.expect(e.login("owner", "owner-password"), http.StatusOK, "admin login").Cookie
	login := e.expect(e.login("bob", "bob-password-1"), http.StatusOK, "bob login")
	bobCookie := login.Cookie
	if got := featureList(t, login); !reflect.DeepEqual(got, allFeatureKeys()) {
		t.Fatalf("login features %v, want the defaults %v", got, allFeatureKeys())
	}

	set := func(feature, value string, want int) resp {
		t.Helper()
		path := fmt.Sprintf("/admin/users/%d/features/%s", bob.ID, feature)
		return e.expect(e.do(http.MethodPut, path, adminCookie, map[string]string{"value": value}), want, feature+"="+value)
	}
	me := func() []string {
		t.Helper()
		return featureList(t, e.expect(e.do(http.MethodGet, "/auth/me", bobCookie, nil), http.StatusOK, "bob /auth/me"))
	}

	r := set("finances", "off", http.StatusOK)
	if r.Body["feature_overrides"].(map[string]any)["finances"] != false {
		t.Fatalf("overrides after off: %s", r.Raw)
	}
	if got := me(); !reflect.DeepEqual(got, without(allFeatureKeys(), "finances")) {
		t.Fatalf("after finances off, bob's session (same cookie) has %v", got)
	}
	set("finances", "off", http.StatusOK) // unchanged: no second event
	set("media", "on", http.StatusOK)
	set("media", "default", http.StatusOK)
	set("finances", "default", http.StatusOK)
	if got := me(); !reflect.DeepEqual(got, allFeatureKeys()) {
		t.Fatalf("back to defaults, bob has %v", got)
	}

	set("nope", "on", http.StatusBadRequest)
	set("finances", "maybe", http.StatusBadRequest)
	e.expect(e.do(http.MethodPut, "/admin/users/9999/features/finances", adminCookie, map[string]string{"value": "on"}), http.StatusNotFound, "unknown user")
	e.expect(e.do(http.MethodPut, fmt.Sprintf("/admin/users/%d/features/finances", bob.ID), bobCookie, map[string]string{"value": "on"}), http.StatusForbidden, "non-admin")

	got := strings.Join(without(e.events(bob.ID), "login_ok:"), " ")
	want := "feature_changed:finances:off feature_changed:media:on feature_changed:media:default feature_changed:finances:default"
	if got != want {
		t.Fatalf("bob's events:\n got %s\nwant %s", got, want)
	}

	set("diet", "off", http.StatusOK)
	users := e.expect(e.do(http.MethodGet, "/admin/users", adminCookie, nil), http.StatusOK, "list users")
	if len(users.Body["features"].([]any)) != len(features.All) {
		t.Fatalf("users list should carry the feature registry: %s", users.Raw)
	}
	bobRow := users.Body["users"].([]any)[1].(map[string]any)
	if !reflect.DeepEqual(bobRow["feature_overrides"], map[string]any{"diet": false}) {
		t.Fatalf("bob's overrides in the list: %v", bobRow["feature_overrides"])
	}
}
