package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestGuestCanViewPostsIndex(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts").AssertOK().AssertInertia("Posts/Index")
}

func TestHomeRedirectsToPostsPageComponent(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Posts/Index")
}

func TestUserCanRegisterAndCreatePost(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Taylor"},
		"email":                 {"taylor@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/posts")

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com"})

	client.Post("/posts", url.Values{
		"title": {"Hello from Laravel Go"},
		"body":  {"This post was created through an Inertia form."},
	}).AssertRedirectContains("/posts/")

	client.AssertDatabaseHas("posts", db.Values{"title": "Hello from Laravel Go"})
}

func TestGuestIsRedirectedFromPostStore(t *testing.T) {
	client := tests.New(t)

	client.Post("/posts", url.Values{"title": {"Nope"}, "body": {"Nope"}}).AssertRedirect("/login")
	client.AssertDatabaseCount("posts", 0)
}

func TestAuthenticatedUserCanCreatePostViaActingAs(t *testing.T) {
	client := tests.New(t)

	hashed, err := hash.Make(client.Context(), "password123")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Dana", Email: "dana@example.com", Password: hashed}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/posts", url.Values{
		"title": {"Second post"},
		"body":  {"Created by an authenticated test user."},
	}).AssertRedirectContains("/posts/")

	client.AssertDatabaseHas("posts", db.Values{"title": "Second post", "user_id": user.ID})
}

func TestStorePostValidationErrors(t *testing.T) {
	client := tests.New(t)

	hashed, err := hash.Make(client.Context(), "password123")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Val", Email: "val@example.com", Password: hashed}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/posts", url.Values{
		"title": {""},
		"body":  {""},
	}).AssertInvalid("title", "body")

	client.AssertDatabaseCount("posts", 0)
}

func TestLoginWithInvalidCredentialsShowsError(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{
		"email":    {"nobody@example.com"},
		"password": {"wrong-password"},
	}).AssertInvalid("email")
}

func TestUserCanLogout(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Log Out"},
		"email":                 {"logout@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/posts")

	client.Post("/logout", url.Values{}).AssertRedirect("/login")

	// After logout, protected action should redirect to login.
	client.Post("/posts", url.Values{"title": {"Nope"}, "body": {"Nope"}}).AssertRedirect("/login")
}

func TestPostsApiReturnsJson(t *testing.T) {
	client := tests.New(t)

	hashed, err := hash.Make(client.Context(), "password123")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Api", Email: "api@example.com", Password: hashed}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	post := models.Post{UserID: user.ID, Title: "API Post", Body: "From test"}
	if err := model.Create(client.Context(), &post); err != nil {
		t.Fatal(err)
	}

	client.Get("/api/posts").AssertOK().AssertJSONFragment(map[string]any{"title": "API Post"})
}

func TestVersionApiReturnsJson(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/version").AssertOK()
}

func TestCanViewSinglePost(t *testing.T) {
	client := tests.New(t)

	hashed, err := hash.Make(client.Context(), "password123")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Viewer", Email: "viewer@example.com", Password: hashed}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	post := models.Post{UserID: user.ID, Title: "Single Post", Body: "Visible on the show page."}
	if err := model.Create(client.Context(), &post); err != nil {
		t.Fatal(err)
	}

	client.Get("/posts/" + fmt.Sprintf("%d", post.ID)).
		AssertOK().
		AssertInertia("Posts/Show")
}

