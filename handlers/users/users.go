package users

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Register struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("O nome é obrigatório."),
			rule.Max(255),
		),
		rule.Field(&f.Email,
			rule.Required.Message("O email é obrigatório."),
			rule.Email.Message("O email deve ser um endereço de email válido."),
			model.Unique[models.User]().Message("Este email já está em uso."),
		),
		rule.Field(&f.Password,
			rule.Required.Message("A senha é obrigatória."),
			rule.Min(6).Message("A senha deve ter pelo menos 6 caracteres."),
			hash.Password,
			rule.Confirmed.Message("A confirmação da senha não corresponde."),
		),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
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

	return web.Created(user)
}
