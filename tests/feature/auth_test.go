package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/accesstokens"
	"app/models"
	"app/tests"
)

func TestUserCanRegisterWithValidData(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{
		"name":                  "Test User",
		"email":                 "test@example.com",
		"password":              "P@ssword123",
		"password_confirmation": "P@ssword123",
	}).
		AssertCreated().
		AssertJSONStructure([]any{"id", "name", "email", "created_at", "updated_at"}).
		AssertJSONMissingPath("password").
		AssertJSON(map[string]any{"name": "Test User", "email": "test@example.com"})

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com"})
}

func TestRegisterRequiresNameEmailAndPassword(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("name", "email", "password")
}

func TestRegisterRejectsAnInvalidEmail(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", registration("testeexample.com", "P@ssword123", "P@ssword123")).
		AssertUnprocessable().
		AssertInvalid("email")
}

func TestRegisterRejectsAMismatchedPasswordConfirmation(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", registration("test@example.com", "P@ssword123", "p@ssword123")).
		AssertUnprocessable().
		AssertInvalidMessage("password", "A confirmação da senha não corresponde.")
}

func TestRegisterRejectsAShortPassword(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", registration("test@example.com", "pass1", "pass1")).
		AssertUnprocessable().
		AssertInvalidMessage("password", "A senha deve ter pelo menos 6 caracteres.")
}

func TestRegisterReportsTheConfirmationBeforeTheMinimumLength(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", registration("test@example.com", "abc", "xyz")).
		AssertUnprocessable().
		AssertJSONPath("errors.password", []string{
			"A confirmação da senha não corresponde.",
			"A senha deve ter pelo menos 6 caracteres.",
		})
}

func TestRegisterRejectsPasswordsLongerThanBcryptAllows(t *testing.T) {
	client := tests.New(t)
	password := strings.Repeat("a", 73)

	client.PostJSON("/api/register", registration("test@example.com", password, password)).
		AssertUnprocessable().
		AssertInvalidMessage("password", "A senha não pode ter mais de 72 bytes.")
}

func TestRegisterRejectsAnEmailAlreadyInUse(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "existing@example.com" })

	client.PostJSON("/api/register", registration("existing@example.com", "P@ssword123", "P@ssword123")).
		AssertUnprocessable().
		AssertInvalidMessage("email", "Este email já está em uso.")
}

func TestUserCanLoginWithValidCredentials(t *testing.T) {
	client := tests.New(t)
	createUserWithPassword(t, client, "test@example.com", "P@ssword123")

	client.PostJSON("/api/login", map[string]any{"email": "test@example.com", "password": "P@ssword123"}).
		AssertOK().
		AssertJSONPath("token_type", "Bearer").
		AssertJSONPathWhere("access_token", func(token string) bool { return token != "" })

	client.AssertDatabaseCount("personal_access_tokens", 1)
}

func TestUserCannotLoginWithAnInvalidPassword(t *testing.T) {
	client := tests.New(t)
	createUserWithPassword(t, client, "test@example.com", "P@ssword123")

	client.PostJSON("/api/login", map[string]any{"email": "test@example.com", "password": "laj@Awd123"}).
		AssertUnprocessable().
		AssertJSON(invalidCredentials())
}

func TestUserCannotLoginWithAnUnknownEmail(t *testing.T) {
	client := tests.New(t)
	createUserWithPassword(t, client, "test@example.com", "P@ssword123")

	client.PostJSON("/api/login", map[string]any{"email": "test2@example.com", "password": "P@ssword123"}).
		AssertUnprocessable().
		AssertJSON(invalidCredentials())
}

func TestLoginRequiresEmailAndPassword(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/login", map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("email", "password")
}

func TestLoginRejectsAnInvalidEmailFormat(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/login", map[string]any{"email": "testexample.com", "password": "P@ssword123"}).
		AssertUnprocessable().
		AssertInvalid("email")
}

func TestAuthenticatedUserCanLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token, err := accesstokens.Issue(client.Context(), &user, "auth_token")
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).PostJSON("/api/logout", nil).
		AssertOK().
		AssertJSON(map[string]any{"message": "Logout realizado com sucesso"})

	client.AssertDatabaseEmpty("personal_access_tokens")
}

func TestLogoutRevokesOnlyTheCurrentToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	current, err := accesstokens.Issue(client.Context(), &user, "auth_token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := accesstokens.Issue(client.Context(), &user, "other_device"); err != nil {
		t.Fatal(err)
	}

	client.WithToken(current).PostJSON("/api/logout", nil).AssertOK()

	client.AssertDatabaseCount("personal_access_tokens", 1)
	client.AssertDatabaseHas("personal_access_tokens", db.Values{"name": "other_device"})
	client.WithToken(current).PostJSON("/api/logout", nil).AssertUnauthorized()
}

func TestUnauthenticatedUserCannotLogout(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/logout", nil).
		AssertUnauthorized().
		AssertExactJSON(map[string]any{"message": "Unauthenticated."})
	client.WithToken("1|not-a-real-token").PostJSON("/api/logout", nil).AssertUnauthorized()
}

func TestAuthenticatedRequestsRecordWhenTheTokenWasLastUsed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token, err := accesstokens.Issue(client.Context(), &user, "auth_token")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("personal_access_tokens", db.Values{"user_id": user.ID, "last_used_at": nil})

	client.WithToken(token).PostJSON("/api/recipes", recipePayload).AssertCreated()

	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"user_id": user.ID, "last_used_at": nil})
}

func TestTokensRecordTheirLastUseOncePerSecond(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	user := client.Create(factories.User)
	api := authenticated(t, client, &user)
	firstUse := client.Now()

	api.PostJSON("/api/recipes", recipePayload).AssertCreated()
	client.Travel(500 * time.Millisecond)
	api.PostJSON("/api/recipes", recipePayload).AssertCreated()

	client.AssertDatabaseHas("personal_access_tokens", db.Values{"user_id": user.ID, "last_used_at": firstUse})

	client.Travel(time.Second)
	api.PostJSON("/api/recipes", recipePayload).AssertCreated()

	client.AssertDatabaseHas("personal_access_tokens", db.Values{"user_id": user.ID, "last_used_at": client.Now()})
}

func TestExpiredTokensAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token, err := accesstokens.Issue(client.Context(), &user, "auth_token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.PersonalAccessToken]().
		WhereEq("user_id", user.ID).
		Update(client.Context(), db.Values{"expires_at": date.Now(client.Context()).Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).PostJSON("/api/recipes", recipePayload).AssertCreated()

	client.Travel(2 * time.Hour)

	client.WithToken(token).PostJSON("/api/recipes", recipePayload).AssertUnauthorized()
}

func registration(email, password, confirmation string) map[string]any {
	return map[string]any{
		"name":                  "Test User",
		"email":                 email,
		"password":              password,
		"password_confirmation": confirmation,
	}
}

func invalidCredentials() map[string]any {
	return map[string]any{
		"message": "As credenciais estão incorretas.",
		"errors":  map[string]any{"email": []string{"As credenciais estão incorretas."}},
	}
}

func createUserWithPassword(t *testing.T, client *laraveltest.Client, email, password string) {
	t.Helper()

	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}

	client.Create(factories.User, func(u *models.User) {
		u.Email = email
		u.Password = hashed
	})
}
