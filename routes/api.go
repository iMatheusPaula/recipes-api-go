package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accesstokens"
	"app/handlers/recipes"
	"app/handlers/reviews"
	"app/handlers/users"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/register", users.Store)
	route.Post("/login", accesstokens.Store)
	route.Middleware(auth.Via(accesstokens.User)).Post("/logout", accesstokens.Destroy)

	route.Prefix("/recipes").Group(func(route *routing.Router) {
		route.Get("/", recipes.Index)
		route.Get("/{recipe}", recipes.Show)
		route.Post("/{recipe}/reviews", reviews.Store)

		route.Middleware(auth.Via(accesstokens.User)).Group(func(route *routing.Router) {
			route.Post("/", recipes.Store)
			route.Put("/{recipe}", recipes.Update)
			route.Delete("/{recipe}", recipes.Destroy)
		})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
