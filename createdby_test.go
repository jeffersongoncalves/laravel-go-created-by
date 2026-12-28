package createdby_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"github.com/jeffersongoncalves/laravel-go-created-by"
)

type User struct{ ID int64 }

func (u User) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string      { return "" }
func (u User) AuthRememberToken() string { return "" }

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
	createdby.Touch(ctx, values)
	return nil
}

func show(id *int64) string {
	if id == nil {
		return "nil"
	}
	return fmt.Sprint(*id)
}

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/store", func(r *web.Request) *web.Response {
				post := Post{Title: "From a form"}
				if err := model.Create(r, &post); err != nil {
					return web.Fail(err)
				}
				return web.Text(show(post.CreatedBy))
			})
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	err := schema.Create(client.Context(), "posts", func(t *schema.Blueprint) {
		t.ID()
		t.String("title")
		createdby.Columns(t, createdby.CreatedBy, createdby.UpdatedBy)
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestHooksStampTheActor(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()

	post := Post{Title: "Hi"}
	if err := model.Create(auth.WithUser(ctx, &User{ID: 7}), &post); err != nil {
		t.Fatal(err)
	}
	if show(post.CreatedBy) != "7" || show(post.UpdatedBy) != "7" {
		t.Errorf("created = %s/%s", show(post.CreatedBy), show(post.UpdatedBy))
	}
	if err := model.Update(auth.WithUser(ctx, &User{ID: 9}), &post, db.Values{"title": "Edited"}); err != nil {
		t.Fatal(err)
	}
	if show(post.CreatedBy) != "7" || show(post.UpdatedBy) != "9" {
		t.Errorf("updated = %s/%s", show(post.CreatedBy), show(post.UpdatedBy))
	}

	seeded := Post{Title: "Seeder"}
	if err := model.Create(ctx, &seeded); err != nil {
		t.Fatal(err)
	}
	if seeded.CreatedBy != nil || createdby.ID(ctx) != nil || createdby.Key(ctx) != nil {
		t.Error("no actor outside a request or WithUser")
	}
	if got := createdby.Key(auth.WithUser(ctx, &User{ID: 3})); got == nil || *got != "3" {
		t.Errorf("Key = %v", got)
	}
}

func TestTheRequestUserIsTheActor(t *testing.T) {
	client := newApp(t)
	client.ActingAs(&User{ID: 1}).Get("/store").AssertOK().AssertSee("1")
	newApp(t).Get("/store").AssertOK().AssertSee("nil")
}

func TestOutsideAnyAppThereIsNoActor(t *testing.T) {
	if createdby.ID(context.Background()) != nil {
		t.Error("background context has no actor")
	}
}
