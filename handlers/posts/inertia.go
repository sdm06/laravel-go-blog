package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func inertiaPosts(r *web.Request, posts []models.Post) *web.Response {
	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func inertiaPost(r *web.Request, post models.Post) *web.Response {
	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}
