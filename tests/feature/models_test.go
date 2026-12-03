package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestARecipeBelongsToItsUserAndHasReviews(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	recipe := client.Create(factories.Recipe.For("user", user))
	client.CreateMany(2, factories.Review.For("recipe", recipe))

	loaded, err := model.Query[models.Recipe]().With("user", "reviews").Find(client.Context(), recipe.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.User == nil || loaded.User.ID != user.ID {
		t.Fatalf("expected recipe to belong to user %d, got %+v", user.ID, loaded.User)
	}
	if len(loaded.Reviews) != 2 {
		t.Fatalf("expected 2 reviews, got %d", len(loaded.Reviews))
	}
}

func TestARecipeAveragesItsReviewRatings(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)
	client.Create(factories.Review.For("recipe", recipe), func(r *models.Review) { r.Rating = 2 })
	client.Create(factories.Review.For("recipe", recipe), func(r *models.Review) { r.Rating = 5 })

	loaded, err := model.Query[models.Recipe]().WithAvg("reviews", "rating").Find(client.Context(), recipe.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.AverageRating == nil || *loaded.AverageRating != 3.5 {
		t.Fatalf("expected average rating 3.5, got %v", loaded.AverageRating)
	}
}

func TestARecipeWithoutReviewsHasNoAverageRating(t *testing.T) {
	client := tests.New(t)
	recipe := client.Create(factories.Recipe)

	loaded, err := model.Query[models.Recipe]().WithAvg("reviews", "rating").Find(client.Context(), recipe.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.AverageRating != nil {
		t.Fatalf("expected no average rating, got %v", *loaded.AverageRating)
	}
}

func TestDeletingAUserDeletesTheirRecipesAndReviews(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	recipe := client.Create(factories.Recipe.For("user", user))
	review := client.Create(factories.Review.For("recipe", recipe))

	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&recipe)
	client.AssertModelMissing(&review)
}

func TestAReviewKeepsItsIPAddressOutOfJSON(t *testing.T) {
	client := tests.New(t)
	review := client.Create(factories.Review, func(r *models.Review) { r.IPAddress = "203.0.113.7" })

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "ip_address": "203.0.113.7"})

	encoded, err := json.Marshal(review)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "203.0.113.7") {
		t.Fatalf("expected IP address to be hidden, got %s", encoded)
	}
}
