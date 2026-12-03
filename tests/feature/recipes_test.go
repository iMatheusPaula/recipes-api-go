package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/handlers/accesstokens"
	"app/models"
	"app/tests"
)

var recipeStructure = []any{
	"id", "name", "description", "ingredients", "instructions", "user_id",
	"created_at", "updated_at", "average_rating",
	map[string]any{
		"user":    []any{"id", "name", "email"},
		"reviews": map[string]any{"*": []any{"id", "recipe_id", "name", "rating", "comment"}},
	},
}

var recipePayload = map[string]any{
	"name":         "Teste receita",
	"description":  "Descrição da receita",
	"ingredients":  "Ingredientes",
	"instructions": "Instruções",
}

func TestUsersCanListAllRecipesWithTheirUserAndReviews(t *testing.T) {
	client := tests.New(t)
	for range 3 {
		recipe := client.Create(factories.Recipe)
		client.CreateMany(2, factories.Review.For("recipe", recipe))
	}

	response := client.GetJSON("/api/recipes").
		AssertOK().
		AssertJSONCount("", 3).
		AssertJSONStructure(map[string]any{"*": recipeStructure})

	for i := range 3 {
		response.
			AssertJSONCount(fmt.Sprintf("%d.reviews", i), 2).
			AssertJSONPathWhere(fmt.Sprintf("%d.user.email", i), func(email string) bool { return email != "" }).
			AssertJSONPathWhere(fmt.Sprintf("%d.average_rating", i), func(average float64) bool { return average >= 1 }).
			AssertJSONMissingPath(fmt.Sprintf("%d.reviews.0.ip_address", i))
	}
}

func TestListingRecipesReturnsAnEmptyListWhenThereAreNone(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/recipes").AssertOK().AssertJSONCount("", 0)
}

func TestUsersCanViewARecipeWithItsRelationships(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)
	reviews := client.CreateMany(3, factories.Review.For("recipe", recipe), func(r *models.Review) { r.Rating = 4 })

	client.GetJSON(recipeURL(recipe.ID)).
		AssertOK().
		AssertJSONStructure(recipeStructure).
		AssertJSON(map[string]any{
			"id":             recipe.ID,
			"name":           recipe.Name,
			"description":    *recipe.Description,
			"ingredients":    recipe.Ingredients,
			"instructions":   recipe.Instructions,
			"user_id":        recipe.UserID,
			"average_rating": 4,
			"user":           map[string]any{"id": recipe.UserID},
			"reviews": []map[string]any{{
				"id":        reviews[0].ID,
				"recipe_id": recipe.ID,
				"name":      *reviews[0].Name,
				"rating":    4,
				"comment":   *reviews[0].Comment,
			}},
		}).
		AssertJSONCount("reviews", 3)
}

func TestViewingAMissingRecipeReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/recipes/999").AssertNotFound()
}

func TestARecipeShowsItsAverageRating(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)
	for _, rating := range []int64{5, 3, 1} {
		client.Create(factories.Review.For("recipe", recipe), func(r *models.Review) { r.Rating = rating })
	}

	client.GetJSON(recipeURL(recipe.ID)).AssertOK().AssertJSONPath("average_rating", 3)
}

func TestAuthenticatedUsersCanCreateARecipeOwnedByThem(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	authenticated(t, client, &user).PostJSON("/api/recipes", recipePayload).
		AssertCreated().
		AssertJSON(recipePayload).
		AssertJSONPath("user_id", user.ID)

	client.AssertDatabaseHas("recipes", db.Values{"name": "Teste receita", "user_id": user.ID})
}

func TestCreatingARecipeRequiresEveryField(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	authenticated(t, client, &user).PostJSON("/api/recipes", map[string]any{}).
		AssertUnprocessable().
		AssertInvalidMessage("name", "O nome da receita é obrigatório.").
		AssertInvalidMessage("description", "A descrição da receita é obrigatória.").
		AssertInvalidMessage("ingredients", "Os ingredientes da receita são obrigatórios.").
		AssertInvalidMessage("instructions", "As instruções da receita são obrigatórias.")
}

func TestCreatingARecipeRejectsValuesThatAreNotText(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	authenticated(t, client, &user).PostJSON("/api/recipes", map[string]any{
		"name":         123,
		"description":  []string{"x"},
		"ingredients":  true,
		"instructions": 4.5,
	}).
		AssertUnprocessable().
		AssertInvalidMessage("name", "O nome da receita deve ser uma string.").
		AssertInvalidMessage("description", "A descrição da receita deve ser uma string.").
		AssertInvalidMessage("ingredients", "Os ingredientes da receita devem ser uma string.").
		AssertInvalidMessage("instructions", "As instruções da receita devem ser uma string.")
}

func TestGuestsCannotCreateARecipe(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/recipes", recipePayload).AssertUnauthorized()

	client.AssertDatabaseEmpty("recipes")
}

func TestOwnersCanUpdateTheirRecipe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	recipe := client.Create(factories.Recipe.For("user", user))

	authenticated(t, client, &user).PutJSON(recipeURL(recipe.ID), recipePayload).
		AssertOK().
		AssertJSON(recipePayload).
		AssertJSONPath("id", recipe.ID).
		AssertJSONPath("user_id", user.ID)

	client.AssertDatabaseHas("recipes", db.Values{
		"id":           recipe.ID,
		"user_id":      user.ID,
		"name":         "Teste receita",
		"description":  "Descrição da receita",
		"ingredients":  "Ingredientes",
		"instructions": "Instruções",
	})
}

func TestOwnersCanUpdateOnlySomeFieldsOfTheirRecipe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	recipe := client.Create(factories.Recipe.For("user", user))

	authenticated(t, client, &user).PutJSON(recipeURL(recipe.ID), map[string]any{"name": "Só o nome"}).
		AssertOK().
		AssertJSONPath("name", "Só o nome").
		AssertJSONPath("ingredients", recipe.Ingredients)
}

func TestOtherUsersCannotUpdateARecipe(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)
	other := client.Create(factories.User)

	authenticated(t, client, &other).PutJSON(recipeURL(recipe.ID), map[string]any{"name": "Atualizando nome"}).
		AssertForbidden()

	client.AssertDatabaseMissing("recipes", db.Values{"id": recipe.ID, "name": "Atualizando nome"})
}

func TestGuestsCannotUpdateARecipe(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	client.PutJSON(recipeURL(recipe.ID), map[string]any{"name": "Atualizando nome"}).AssertUnauthorized()

	client.AssertDatabaseMissing("recipes", db.Values{"id": recipe.ID, "name": "Atualizando nome"})
}

func TestOwnersCanDeleteTheirRecipe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	recipe := client.Create(factories.Recipe.For("user", user))

	authenticated(t, client, &user).DeleteJSON(recipeURL(recipe.ID)).AssertNoContent()

	client.AssertModelMissing(&recipe)
}

func TestOtherUsersCannotDeleteARecipe(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)
	other := client.Create(factories.User)

	authenticated(t, client, &other).DeleteJSON(recipeURL(recipe.ID)).AssertForbidden()

	client.AssertModelExists(&recipe)
}

func TestGuestsCannotDeleteARecipe(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	client.DeleteJSON(recipeURL(recipe.ID)).AssertUnauthorized()

	client.AssertModelExists(&recipe)
}

func TestDeletingAMissingRecipeReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	authenticated(t, client, &user).DeleteJSON("/api/recipes/999").AssertNotFound()
}

func authenticated(t *testing.T, client *laraveltest.Client, user *models.User) *laraveltest.Client {
	t.Helper()

	token, err := accesstokens.Issue(client.Context(), user, "auth_token")
	if err != nil {
		t.Fatal(err)
	}

	return client.WithToken(token)
}

func recipeURL(id int64) string {
	return fmt.Sprintf("/api/recipes/%d", id)
}
