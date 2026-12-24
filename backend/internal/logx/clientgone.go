package logx

import (
	"context"
	"errors"
)

// StatusClientClosed answers a request whose client went away before the response (nginx's 499).
// Nobody receives it; it keeps the access log from showing the abort as a server error.
const StatusClientClosed = 499

// ClientGone reports whether ctx, a request context, was cancelled because the client
// disconnected (a search aborted by the next keystroke, navigating away). Errors that follow from
// it are not server faults.
func ClientGone(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}
