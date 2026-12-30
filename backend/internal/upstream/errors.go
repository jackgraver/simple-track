package upstream

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
)

var (
	// ErrNotConfigured: the provider has no credentials, or rejected them.
	ErrNotConfigured = errors.New("upstream is not configured")
	ErrNotFound      = errors.New("upstream has no such record")
	// ErrFailed: the provider couldn't answer. ErrOpen and ErrThrottled are kinds of it.
	ErrFailed = errors.New("upstream request failed")
	// ErrOpen: not asked, because the circuit breaker is open.
	ErrOpen = fmt.Errorf("%w: circuit open", ErrFailed)
	// ErrThrottled: over our own rate limit or the provider's.
	ErrThrottled = fmt.Errorf("%w: rate limited", ErrFailed)
)

// detailError wraps a sentinel with detail for the server log. Error() returns only the sentinel
// text, so nothing about the request (URL, query, API key) or the response body can reach a
// client that prints the error. Use Detail for logging.
type detailError struct {
	sentinel error
	detail   string
}

func (e *detailError) Error() string { return e.sentinel.Error() }
func (e *detailError) Unwrap() error { return e.sentinel }

// Errorf returns an error that is sentinel, with a formatted detail only Detail shows.
func Errorf(sentinel error, format string, args ...any) error {
	return &detailError{sentinel: sentinel, detail: fmt.Sprintf(format, args...)}
}

// Detail returns a log-safe description of err: the sentinel plus any recorded detail, with
// key/token query parameters redacted.
func Detail(err error) string {
	if err == nil {
		return ""
	}
	var de *detailError
	if errors.As(err, &de) && de.detail != "" {
		return de.sentinel.Error() + ": " + redact(de.detail)
	}
	return redact(err.Error())
}

var secretParamRe = regexp.MustCompile(`(?i)\b(api_key|apikey|key|token|access_token|authorization)=[^&\s"']*`)

// redact masks secret-looking query parameters in free text.
func redact(s string) string {
	return secretParamRe.ReplaceAllString(s, "$1=REDACTED")
}

// transportDetail describes an http.Client error without the request URL's query string.
func transportDetail(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		u := ue.URL
		if parsed, perr := url.Parse(u); perr == nil {
			parsed.RawQuery = ""
			parsed.User = nil
			u = parsed.String()
		} else {
			u = redact(u)
		}
		return fmt.Sprintf("%s %q: %s", ue.Op, u, redact(ue.Err.Error()))
	}
	return redact(err.Error())
}
