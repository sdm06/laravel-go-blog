package posts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeForm struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *storeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().With("user").Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertiaPosts(r, posts)
}

func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().With("user").FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertiaPost(r, post)
}

func Store(r *web.Request) *web.Response {
	user := auth.User[models.User](r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	form, err := r.Validate[storeForm]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{UserID: user.ID, Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", post.ID)
}
