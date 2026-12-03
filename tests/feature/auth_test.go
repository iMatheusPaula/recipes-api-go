package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"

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
		AssertJSON(map[string]any{"name": "Test User", "email": "test@example.com"}).
		AssertJSONMissingPath("password")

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
		AssertInvalid("password")
}

func TestRegisterRejectsAShortPassword(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", registration("test@example.com", "pass1", "pass1")).
		AssertUnprocessable().
		AssertInvalid("password")
}

func TestRegisterRejectsAnEmailAlreadyInUse(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "existing@example.com" })

	client.PostJSON("/api/register", registration("existing@example.com", "P@ssword123", "P@ssword123")).
		AssertUnprocessable().
		AssertInvalid("email")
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

	client.PostJSON("/api/logout", nil).AssertUnauthorized()
	client.WithToken("1|not-a-real-token").PostJSON("/api/logout", nil).AssertUnauthorized()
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
