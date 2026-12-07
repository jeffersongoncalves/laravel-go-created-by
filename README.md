![Laravel Go Created By](banners/laravel-go-created-by.png)

# Laravel Go Created By

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-created-by?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-created-by/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-created-by/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-created-by/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-created-by?style=flat-square)](LICENSE.md)

Track which user created, updated, deleted or restored a model in [Laravel for Go](https://go.laravel.com): model hooks stamp `created_by` / `updated_by` / `deleted_by` / `restored_by` from the context's user.

Go port of [jeffersongoncalves/laravel-created-by](https://github.com/jeffersongoncalves/laravel-created-by). There is no middleware or package to register: the actor is `auth.ID(ctx)`, which is the logged-in user during a request and the user attached with `auth.WithUser` in jobs, commands, scheduled tasks and tests.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-created-by
```

```go
import createdby "github.com/jeffersongoncalves/laravel-go-created-by"
```

## Usage

Migration:

```go
schema.Create(ctx, "posts", func(t *schema.Blueprint) {
	t.ID()
	t.String("title")
	createdby.Columns(t, createdby.CreatedBy, createdby.UpdatedBy) // nullable foreign ids
	// createdby.Columns(t) adds all five: created_by, updated_by, deleted_by, restored_by, restored_at
})
```

Model hooks:

```go
type Post struct {
	ID        int64
	Title     string
	CreatedBy *int64
	UpdatedBy *int64
}

func (p *Post) Creating(ctx context.Context) error {
	p.CreatedBy, p.UpdatedBy = createdby.ID(ctx), createdby.ID(ctx)
	return nil
}

func (p *Post) Updating(ctx context.Context, values db.Values) error {
	createdby.Touch(ctx, values) // values["updated_by"] = createdby.ID(ctx)
	return nil
}
```

`createdby.ID(ctx)` is `*int64` (nil for a guest or no user); `createdby.Key(ctx)` is `*string` for UUID / ULID user keys.

Outside a request:

```go
ctx = auth.WithUser(ctx, &admin)
model.Create(ctx, &post) // created_by = admin.ID
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
