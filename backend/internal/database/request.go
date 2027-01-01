package database

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"sync"
	"time"

	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Per-request database handle (docs/ARCHITECTURE.md, "Per-request database handle").
//
// Middleware gives every request a lazy transaction. Request code reaches the database only
// through From(ctx): the first call begins the transaction and sets the request's identity
// with set_config(..., true), which is transaction-local, so it never leaks to the next user
// of the pooled connection. A request that never calls From never holds a connection.
//
// The transaction commits just before the response is written when the status is below 400,
// and rolls back on 4xx/5xx, on a panic, and when the request context ends first (client gone).
// A nested db.Transaction(...) inside a request is a savepoint.

// Identity is who a request acts as. UserID and IsAdmin are the signed-in user, and what
// row-level security sees (app.user_id, app.is_admin). OwnerID is set when they act on
// someone else's data through a grant (auth.Need): Owned and the Owner stamp then use it, while
// RLS still checks the grant against UserID.
type Identity struct {
	UserID  uint
	IsAdmin bool
	OwnerID uint
}

// Owner is whose data the request reads and writes: OwnerID when set, else the signed-in user.
func (i Identity) Owner() uint {
	if i.OwnerID != 0 {
		return i.OwnerID
	}
	return i.UserID
}

// ErrRequestDone is the error From's handle carries once the request transaction has been
// committed or rolled back (the response is already on its way).
var ErrRequestDone = errors.New("database: request transaction already finished")

// Request is one request's lazy transaction. Create it with WithTx.
type Request struct {
	mu          sync.Mutex
	root        *gorm.DB
	ctx         context.Context
	identity    *Identity
	tx          *gorm.DB
	txBegan     time.Time // when the transaction began, for the held-connection time
	begunErr    error
	done        bool
	always      []func(*gorm.DB) error // registered by Always, run by RunAlways
	afterCommit []func()               // registered by AfterCommit, run by Commit
}

// handle is the context value: a request transaction or, for tools and tests, a plain *gorm.DB.
type handle struct {
	req *Request
	db  *gorm.DB
}

type handleKey struct{}

// WithTx returns ctx carrying a lazy transaction on root. The caller owns the Request and must
// end it with Commit or Rollback (Middleware does both).
func WithTx(ctx context.Context, root *gorm.DB) (context.Context, *Request) {
	req := &Request{root: root, ctx: ctx}
	return context.WithValue(ctx, handleKey{}, handle{req: req}), req
}

// WithDB returns ctx whose From is db itself, with no request transaction and no identity.
// For tools, tests and the auth lookup that runs before the request has a user; never for
// request handlers.
func WithDB(ctx context.Context, db *gorm.DB) context.Context {
	return context.WithValue(ctx, handleKey{}, handle{db: db})
}

// From returns the database handle for ctx: the request transaction (begun on first use) or the
// db given to WithDB. It panics when ctx carries neither, which is a wiring bug (a route outside
// Middleware, or a test that forgot WithDB). A *gin.Context is read through its request context.
//
// If the transaction can't begin, or has already finished, the returned handle carries that
// error, so the query fails like any other database error.
func From(ctx context.Context) *gorm.DB {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, ok := ctx.Value(handleKey{}).(handle)
	switch {
	case !ok:
		panic("database.From: no database handle on the context (route outside database.Middleware, or a test without database.WithDB)")
	case h.db != nil:
		return h.db.WithContext(ctx)
	}
	tx, err := h.req.begin()
	if err != nil {
		// A handle that can't reach the pool: its queries fail with err, and a Transaction(...)
		// on it can't begin a real (identity-less) transaction either.
		errDB := h.req.root.Session(&gorm.Session{NewDB: true, Context: ctx})
		errDB.Statement.ConnPool = failedPool{err}
		_ = errDB.AddError(err)
		return errDB
	}
	return tx.Session(&gorm.Session{NewDB: true, Context: ctx})
}

// failedPool is the connection of From's error handle: every call fails with err.
type failedPool struct{ err error }

func (p failedPool) PrepareContext(context.Context, string) (*sql.Stmt, error) { return nil, p.err }
func (p failedPool) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, p.err
}
func (p failedPool) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, p.err
}
func (p failedPool) QueryRowContext(context.Context, string, ...any) *sql.Row { return nil }

// Optional runs fn, whose database errors the caller deliberately ignores (best-effort reads), so
// that a failing statement doesn't abort the request transaction: inside one, fn runs in a
// savepoint; otherwise (WithDB) it just runs. fn queries through From(ctx) as usual.
func Optional(ctx context.Context, fn func() error) error {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	if h, ok := ctx.Value(handleKey{}).(handle); !ok || h.req == nil {
		return fn()
	}
	// The savepoint lives on the request's connection, which From(ctx) also uses.
	return From(ctx).Transaction(func(*gorm.DB) error { return fn() })
}

// SetIdentity sets the request's identity: AuthMiddleware calls it once it knows the user. It
// applies to the transaction when it begins, or right away if it already has. ctx without a
// request transaction (WithDB, or none) is a no-op.
func SetIdentity(ctx context.Context, id Identity) error {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, ok := ctx.Value(handleKey{}).(handle)
	if !ok || h.req == nil {
		return nil
	}
	return h.req.setIdentity(id)
}

// SetOwner makes the request act on ownerID's data (Identity.OwnerID). Call it only after
// checking that the signed-in user may (auth.Need does). It fails with ErrNoIdentity when the
// request has no identity yet. ctx without a request transaction is a no-op.
func SetOwner(ctx context.Context, ownerID uint) error {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, ok := ctx.Value(handleKey{}).(handle)
	if !ok || h.req == nil {
		return nil
	}
	h.req.mu.Lock()
	defer h.req.mu.Unlock()
	if h.req.identity == nil {
		return ErrNoIdentity
	}
	h.req.identity.OwnerID = ownerID
	return nil
}

func (r *Request) setIdentity(id Identity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.identity = &id
	if r.tx == nil || r.done {
		return nil
	}
	return applyIdentity(r.tx, id)
}

func (r *Request) begin() (*gorm.DB, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.done:
		return nil, ErrRequestDone
	case r.begunErr != nil:
		return nil, r.begunErr
	case r.tx != nil:
		return r.tx, nil
	}
	// BeginTx with the request context: database/sql rolls the transaction back by itself if
	// the request ends (client disconnect, server shutdown) before Commit.
	beginAt := time.Now()
	tx := r.root.WithContext(r.ctx).Begin()
	// Beginning takes a pooled connection, so this is the pool wait (plus the BEGIN round trip).
	logx.EventFrom(r.ctx).RecordConnWait(time.Since(beginAt))
	if tx.Error != nil {
		r.begunErr = tx.Error
		return nil, tx.Error
	}
	if r.identity != nil {
		if err := applyIdentity(tx, *r.identity); err != nil {
			tx.Rollback()
			r.begunErr = err
			return nil, err
		}
	}
	r.tx = tx
	r.txBegan = time.Now()
	return tx, nil
}

// applyIdentity sets app.user_id and app.is_admin for the rest of the transaction. SQLite (module
// tests) has neither set_config nor row-level security, so it is skipped there.
func applyIdentity(tx *gorm.DB, id Identity) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	return tx.Exec("SELECT set_config('app.user_id', ?, true), set_config('app.is_admin', ?, true)",
		strconv.FormatUint(uint64(id.UserID), 10), strconv.FormatBool(id.IsAdmin)).Error
}

// Begun reports whether the transaction has started (tests use it to check that a request
// didn't hold a connection).
func (r *Request) Begun() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tx != nil
}

// Commit commits the transaction if it began. Later From calls get ErrRequestDone.
func (r *Request) Commit() error {
	if err := r.finish(true); err != nil {
		return err
	}
	r.mu.Lock()
	fns := r.afterCommit
	r.afterCommit = nil
	r.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
	return nil
}

// Rollback rolls the transaction back if it began. Later From calls get ErrRequestDone.
func (r *Request) Rollback() error {
	r.mu.Lock()
	r.afterCommit = nil
	r.mu.Unlock()
	return r.finish(false)
}

func (r *Request) finish(commit bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.done {
		return nil
	}
	r.done = true
	if r.tx == nil {
		return nil
	}
	// The connection goes back to the pool when Commit/Rollback returns.
	defer func() { logx.EventFrom(r.ctx).RecordTxHeld(time.Since(r.txBegan)) }()
	if commit {
		return r.tx.Commit().Error
	}
	return r.tx.Rollback().Error
}

// CreateInSavepoint inserts value in a savepoint, for callers that recover from the insert
// failing (a unique violation from a concurrent replay, then reading the winner's row). On
// Postgres a failed statement aborts the whole transaction; the savepoint keeps the request's
// transaction usable for that follow-up read.
//
// Associations aren't written (Omit(clause.Associations)): nested structs on value are
// ignored, so a request can't create or overwrite rows through them.
func CreateInSavepoint(db *gorm.DB, value any) error {
	return db.Transaction(func(sp *gorm.DB) error { return sp.Omit(clause.Associations).Create(value).Error })
}
