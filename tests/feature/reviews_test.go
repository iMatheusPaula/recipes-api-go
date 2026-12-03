package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestsCanReviewARecipe(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	client.PostJSON(reviewsURL(recipe.ID), map[string]any{
		"name":    "Teste review",
		"rating":  2,
		"comment": "Comentário sobre a receita",
	}).
		AssertCreated().
		AssertJSONStructure([]any{"id", "recipe_id", "name", "rating", "comment", "created_at", "updated_at"}).
		AssertJSON(map[string]any{"recipe_id": recipe.ID, "name": "Teste review", "rating": 2}).
		AssertJSONMissingPath("ip_address")

	client.AssertDatabaseHas("reviews", db.Values{
		"recipe_id": recipe.ID,
		"name":      "Teste review",
		"rating":    2,
		"comment":   "Comentário sobre a receita",
	})
}

func TestReviewingARecipeRequiresARating(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	client.PostJSON(reviewsURL(recipe.ID), map[string]any{"name": "Teste review", "comment": "Comentário"}).
		AssertUnprocessable().
		AssertInvalidMessage("rating", "A avaliação é obrigatória.")
}

func TestReviewNamesAndCommentsMustBeText(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	client.PostJSON(reviewsURL(recipe.ID), map[string]any{"name": 123, "comment": []int{1}, "rating": 3}).
		AssertUnprocessable().
		AssertInvalidMessage("name", "O nome deve ser uma string válida.").
		AssertInvalidMessage("comment", "O comentário deve ser uma string válida.")
}

func TestReviewRatingsMustBeBetweenOneAndFive(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	for _, rating := range []any{0, 6, "cinco"} {
		client.PostJSON(reviewsURL(recipe.ID), map[string]any{"rating": rating}).
			AssertUnprocessable().
			AssertInvalid("rating")
	}

	client.AssertDatabaseEmpty("reviews")
}

func TestTheSameIPAddressCannotReviewARecipeTwice(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	client.PostJSON(reviewsURL(recipe.ID), map[string]any{"rating": 4, "comment": "Comentário sobre a receita"}).
		AssertCreated()

	client.PostJSON(reviewsURL(recipe.ID), map[string]any{"rating": 1, "comment": "Tentando comentar de novo"}).
		AssertUnprocessable().
		AssertInvalidMessage("review", "Você já avaliou esta receita.")

	client.AssertDatabaseCount("reviews", 1)
}

func TestTheSameIPAddressCanReviewDifferentRecipes(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.Recipe)
	second := client.Create(factories.Recipe)

	client.PostJSON(reviewsURL(first.ID), map[string]any{"rating": 4}).AssertCreated()
	client.PostJSON(reviewsURL(second.ID), map[string]any{"rating": 5}).AssertCreated()

	client.AssertDatabaseCount("reviews", 2)
}

func TestReviewingAMissingRecipeReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.PostJSON(reviewsURL(999), map[string]any{"rating": 4}).AssertNotFound()
}

func reviewsURL(recipeID int64) string {
	return fmt.Sprintf("/api/recipes/%d/reviews", recipeID)
}
