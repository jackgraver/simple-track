package lookup

import (
	"context"
	"errors"
	"testing"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/upstream"
)

type fakeProvider struct {
	name  string
	err   error
	calls int
}

func (p *fakeProvider) Name() string { return p.name }

func (p *fakeProvider) Search(_ context.Context, _ mediatype.Type, query string) ([]Result, error) {
	p.calls++
	if p.err != nil {
		return nil, p.err
	}
	return []Result{{Source: p.name, Title: query}}, nil
}

func (p *fakeProvider) Details(_ context.Context, id string) (*Result, error) {
	p.calls++
	if p.err != nil {
		return nil, p.err
	}
	return &Result{Source: p.name, ExternalID: id}, nil
}

func fakeService(first, second *fakeProvider, disabled ...string) *Service {
	return newService(map[mediatype.Type][]Provider{mediatype.Movie: {first, second}}, disabled)
}

func TestSearchFallsBackToTheNextProvider(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second error
		disabled      []string
		want          string
		wantErr       error
	}{
		{name: "first answers", want: "a"},
		{name: "first is down", first: upstream.ErrOpen, want: "b"},
		{name: "first has no key", first: ErrNotConfigured, want: "b"},
		{name: "first is disabled", disabled: []string{"a"}, want: "b"},
		{name: "both down", first: upstream.ErrOpen, second: upstream.ErrThrottled, wantErr: upstream.ErrOpen},
		{name: "no key, then down", first: ErrNotConfigured, second: upstream.ErrThrottled, wantErr: upstream.ErrThrottled},
		{name: "both disabled", disabled: []string{"a", "b"}, wantErr: ErrNotConfigured},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := fakeService(&fakeProvider{name: "a", err: tc.first}, &fakeProvider{name: "b", err: tc.second}, tc.disabled...)
			results, err := s.Search(context.Background(), mediatype.Movie, "heat")
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil || len(results) != 1 || results[0].Source != tc.want {
				t.Fatalf("results = %+v, %v; want one from %s", results, err, tc.want)
			}
		})
	}
}

func TestDetailsStayWithTheirProvider(t *testing.T) {
	a, b := &fakeProvider{name: "a", err: ErrUpstream}, &fakeProvider{name: "b"}
	s := fakeService(a, b)
	if _, err := s.Details(context.Background(), "a", "1"); !errors.Is(err, ErrUpstream) || b.calls != 0 {
		t.Fatalf("err = %v with %d calls to b; ids of one provider mean nothing to another", err, b.calls)
	}
	s = fakeService(a, b, "b")
	if _, err := s.Details(context.Background(), "b", "1"); !errors.Is(err, ErrNotConfigured) || b.calls != 0 {
		t.Fatalf("err = %v with %d calls to a disabled provider", err, b.calls)
	}
}

func TestRepeatsAreCachedPerNormalizedQuery(t *testing.T) {
	a := &fakeProvider{name: "a"}
	s := fakeService(a, &fakeProvider{name: "b"})
	for _, q := range []string{"Blade Runner", " blade  runner "} {
		results, err := s.Search(context.Background(), mediatype.Movie, q)
		if err != nil || results[0].Title != "Blade Runner" {
			t.Fatalf("results = %+v, %v", results, err)
		}
		results[0].Title = "changed by the caller"
	}
	for range 2 {
		if _, err := s.Details(context.Background(), "a", "1"); err != nil {
			t.Fatal(err)
		}
	}
	if a.calls != 2 {
		t.Fatalf("%d calls, want one search and one details", a.calls)
	}
	s.Reset()
	if _, err := s.Search(context.Background(), mediatype.Movie, "blade runner"); err != nil || a.calls != 3 {
		t.Fatalf("err = %v, %d calls; Reset should empty the cache", err, a.calls)
	}
}
