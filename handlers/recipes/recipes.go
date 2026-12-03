package recipes

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreRecipe struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Ingredients  string `json:"ingredients"`
	Instructions string `json:"instructions"`
}

func (f *StoreRecipe) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("O nome da receita é obrigatório."),
			rule.Max(255).Message("O nome da receita não pode exceder 255 caracteres."),
		).Invalid("O nome da receita deve ser uma string."),
		rule.Field(&f.Description,
			rule.Required.Message("A descrição da receita é obrigatória."),
		).Invalid("A descrição da receita deve ser uma string."),
		rule.Field(&f.Ingredients,
			rule.Required.Message("Os ingredientes da receita são obrigatórios."),
		).Invalid("Os ingredientes da receita devem ser uma string."),
		rule.Field(&f.Instructions,
			rule.Required.Message("As instruções da receita são obrigatórias."),
		).Invalid("As instruções da receita devem ser uma string."),
	)
}

type UpdateRecipe struct {
	Name         validation.Sometimes[string] `json:"name"`
	Description  validation.Sometimes[string] `json:"description"`
	Ingredients  validation.Sometimes[string] `json:"ingredients"`
	Instructions validation.Sometimes[string] `json:"instructions"`
}

func (f *UpdateRecipe) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("O nome da receita é obrigatório."),
			rule.Max(255).Message("O nome da receita não pode exceder 255 caracteres."),
		).Invalid("O nome da receita deve ser uma string."),
		rule.Field(&f.Description,
			rule.Required.Message("A descrição da receita é obrigatória."),
		).Invalid("A descrição da receita deve ser uma string."),
		rule.Field(&f.Ingredients,
			rule.Required.Message("Os ingredientes da receita são obrigatórios."),
		).Invalid("Os ingredientes da receita devem ser uma string."),
		rule.Field(&f.Instructions,
			rule.Required.Message("As instruções da receita são obrigatórias."),
		).Invalid("As instruções da receita devem ser uma string."),
	)
}

func Index(r *web.Request) *web.Response {
	recipes, err := model.Query[models.Recipe]().
		With("user", "reviews").
		WithAvg("reviews", "rating").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(recipes)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRecipe]()
	if err != nil {
		return web.Fail(err)
	}

	recipe := models.Recipe{
		Name:         form.Name,
		Description:  &form.Description,
		Ingredients:  form.Ingredients,
		Instructions: form.Instructions,
		UserID:       r.User[models.User]().ID,
	}
	if err := model.Create(r, &recipe); err != nil {
		return web.Fail(err)
	}

	return web.Created(recipe)
}

func Show(r *web.Request) *web.Response {
	recipe, err := model.Query[models.Recipe]().
		With("user", "reviews").
		WithAvg("reviews", "rating").
		FromRoute(r, "recipe")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(recipe)
}

func Update(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r, "recipe")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateRecipe(&recipe)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRecipe]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &recipe, db.Values{
		"name":         form.Name,
		"description":  form.Description,
		"ingredients":  form.Ingredients,
		"instructions": form.Instructions,
	}); err != nil {
		return web.Fail(err)
	}

	updated, err := model.Query[models.Recipe]().WithAvg("reviews", "rating").Find(r, recipe.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(updated)
}

func Destroy(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r, "recipe")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteRecipe(&recipe)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &recipe); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
