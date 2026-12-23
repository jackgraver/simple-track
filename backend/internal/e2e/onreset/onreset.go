// Package onreset lets modules with in-process state (caches, circuit breakers) clear it between
// e2e tests. Nothing calls Run outside the e2e build. It is apart from internal/e2e because that
// package imports the modules, for its seeds.
package onreset

import "sync"

var (
	mu    sync.Mutex
	hooks []func()
)

// Do registers fn to run on every POST /__e2e/reset.
func Do(fn func()) {
	mu.Lock()
	defer mu.Unlock()
	hooks = append(hooks, fn)
}

// Run calls every registered hook.
func Run() {
	mu.Lock()
	defer mu.Unlock()
	for _, fn := range hooks {
		fn()
	}
}
