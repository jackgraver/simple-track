//go:build e2e

package site

// The e2e suite's fake upstream is on localhost. A build tag, not an env var, so no production
// setting can turn the address check off.
const allowPrivate = true
