// Package createdby tracks which user created, updated, deleted or restored a model in Laravel
// for Go. Model hooks read the actor from their context with [ID] (or [Key] for string keys):
// the logged-in user during a request, the user attached with auth.WithUser in jobs, commands
// and tests, nil otherwise. [Columns] adds the nullable columns to a migration.
package createdby

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Column names.
const (
	CreatedBy  = "created_by"
	UpdatedBy  = "updated_by"
	DeletedBy  = "deleted_by"
	RestoredBy = "restored_by"
	RestoredAt = "restored_at"
)

// ID is the actor's integer id, or nil for a guest, a non-integer id or no actor.
// ponytail: no middleware like the PHP/Rust packages: auth.ID already reads the request's user.
func ID(ctx context.Context) *int64 {
	id, err := strconv.ParseInt(auth.ID(ctx), 10, 64)
	if err != nil {
		return nil
	}
	return &id
}

// Key is the actor's id as text (UUID / ULID keys), or nil.
func Key(ctx context.Context) *string {
	if id := auth.ID(ctx); id != "" {
		return &id
	}
	return nil
}

// Touch sets updated_by to the actor in an Updating hook's values.
func Touch(ctx context.Context, values db.Values) {
	values[UpdatedBy] = ID(ctx)
}

// Columns adds nullable blame columns to a migration (all five when none are named):
// *_by columns as foreign ids, *_at columns as timestamps.
func Columns(t *schema.Blueprint, columns ...string) {
	if len(columns) == 0 {
		columns = []string{CreatedBy, UpdatedBy, DeletedBy, RestoredBy, RestoredAt}
	}
	for _, column := range columns {
		if strings.HasSuffix(column, "_at") {
			t.Timestamp(column).Nullable()
		} else {
			t.ForeignID(column).Nullable()
		}
	}
}
