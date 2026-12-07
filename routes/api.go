package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/posts", postsIndex)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func postsIndex(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().With("user").Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": posts})
}
