package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// SIGTERM (ctx cancelled) lets a request that is already running finish, then serve returns.
func TestServeDrainsInFlightRequests(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		io.WriteString(w, "done")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := newHTTPServer(ln.Addr().String(), mux)
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() {
		served <- serveListener(ctx, srv, ln, nil, shutdownPlan{draining: new(atomic.Bool), grace: 5 * time.Second})
	}()

	type result struct {
		body string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			got <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		got <- result{string(b), err}
	}()

	<-started
	cancel() // the signal arrives mid-request
	select {
	case err := <-served:
		t.Fatalf("serve returned before the in-flight request finished: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	// New connections are refused while draining.
	if c, err := net.DialTimeout("tcp", ln.Addr().String(), time.Second); err == nil {
		c.Close()
		t.Error("listener still accepting during shutdown")
	}
	close(release)

	if r := <-got; r.err != nil || r.body != "done" {
		t.Fatalf("in-flight request: body=%q err=%v", r.body, r.err)
	}
	if err := <-served; err != nil {
		t.Fatalf("serve: %v", err)
	}
}

// Requests still running after the grace period are cut off and serve reports it.
func TestServeGivesUpAfterGrace(t *testing.T) {
	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/stuck", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() {
		served <- serveListener(ctx, newHTTPServer(ln.Addr().String(), mux), ln, nil, shutdownPlan{draining: new(atomic.Bool), grace: 200 * time.Millisecond})
	}()
	go http.Get("http://" + ln.Addr().String() + "/stuck")
	<-started
	cancel()
	select {
	case err := <-served:
		if err == nil {
			t.Fatal("want a shutdown error after the grace period")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not give up after the grace period")
	}
}

// With a drain delay, health fails at once while the node keeps serving and accepting, and only
// afterwards does it stop accepting connections.
func TestServeLeavesRotationBeforeShuttingDown(t *testing.T) {
	var draining atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	const drain = 300 * time.Millisecond
	go func() {
		served <- serveListener(ctx, newHTTPServer(ln.Addr().String(), mux), ln, nil, shutdownPlan{draining: &draining, drain: drain, grace: time.Second})
	}()
	cancel()
	deadline := time.Now().Add(time.Second)
	for !draining.Load() {
		if time.Now().After(deadline) {
			t.Fatal("never started draining")
		}
		time.Sleep(time.Millisecond)
	}
	resp, err := http.Get("http://" + ln.Addr().String() + "/ok")
	if err != nil {
		t.Fatalf("request during the drain delay: %v", err)
	}
	resp.Body.Close()
	if !resp.Close {
		t.Error("keep-alive still offered while draining")
	}
	select {
	case err := <-served:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(drain + 2*time.Second):
		t.Fatal("serve did not stop after the drain delay")
	}
	if c, err := net.DialTimeout("tcp", ln.Addr().String(), time.Second); err == nil {
		c.Close()
		t.Error("listener still accepting after shutdown")
	}
}

func TestShutdownPlanKeepsGraceForRequests(t *testing.T) {
	plan, err := shutdownPlanFor(new(atomic.Bool), 5*time.Second)
	if err != nil || plan.drain+plan.grace != shutdownTimeout {
		t.Fatalf("plan %+v, err %v", plan, err)
	}
	if _, err := shutdownPlanFor(new(atomic.Bool), shutdownTimeout); err == nil {
		t.Fatal("a drain delay that leaves requests no grace was accepted")
	}
}
