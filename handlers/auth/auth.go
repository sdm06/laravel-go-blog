package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type registerForm struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *registerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[registerForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return laravelauth.RedirectIntendedRoute("posts.index")
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	return laravelauth.RedirectIntendedRoute("posts.index")
}

func Logout(r *web.Request) *web.Response {
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
