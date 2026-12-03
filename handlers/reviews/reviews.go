package reviews

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreReview struct {
	Name    *string `json:"name"`
	Rating  int64   `json:"rating"`
	Comment *string `json:"comment"`
}

func (f *StoreReview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Max(50).Message("O nome não pode ter mais de 50 caracteres."),
		).Invalid("O nome deve ser uma string válida."),
		rule.Field(&f.Rating,
			rule.Required.Message("A avaliação é obrigatória."),
			rule.Between(1, 5).Message("A avaliação deve estar entre 1 e 5."),
		).Invalid("A avaliação deve ser um número inteiro."),
		rule.Field(&f.Comment).Invalid("O comentário deve ser uma string válida."),
	)
}

func Store(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r, "recipe")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreReview]()
	if err != nil {
		return web.Fail(err)
	}

	reviewed, err := model.Query[models.Review]().
		WhereEq("recipe_id", recipe.ID).
		WhereEq("ip_address", r.IP()).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if reviewed {
		return web.Invalid("review", "Você já avaliou esta receita.")
	}

	review := models.Review{
		RecipeID:  recipe.ID,
		Name:      form.Name,
		Rating:    form.Rating,
		Comment:   form.Comment,
		IPAddress: r.IP(),
	}
	if err := model.Create(r, &review); err != nil {
		return web.Fail(err)
	}

	return web.Created(review)
}
