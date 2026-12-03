package accesstokens

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const invalidCredentials = "As credenciais estão incorretas."

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("O email é obrigatório."),
			rule.Email.Message("O email deve ser um endereço de email válido."),
		),
		rule.Field(&f.Password, rule.Required.Message("A senha é obrigatória.")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("email", invalidCredentials)
	}
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("email", invalidCredentials)
	}

	token, err := Issue(r, &user, "auth_token")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"access_token": token, "token_type": "Bearer"})
}

func Destroy(r *web.Request) *web.Response {
	tokenID, hashed, ok := parse(r.BearerToken())
	if !ok {
		return web.Fail(auth.ErrUnauthenticated)
	}

	if _, err := model.Query[models.PersonalAccessToken]().
		WhereEq("id", tokenID).
		WhereEq("token", hashed).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Logout realizado com sucesso"})
}

// Issue creates a token in Sanctum's "{id}|{secret}" format, storing only the secret's hash.
func Issue(ctx context.Context, user *models.User, name string) (string, error) {
	secret := str.Random(40)

	token := models.PersonalAccessToken{UserID: user.ID, Name: name, Token: hashOf(secret)}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return fmt.Sprintf("%d|%s", token.ID, secret), nil
}

// User is the request guard for routes that require a bearer token.
func User(r *web.Request) (*models.User, error) {
	token, err := current(r)
	if err != nil || token == nil {
		return nil, err
	}

	// Like Sanctum, write only when the second changes: Eloquent compares datetimes to the second.
	now := date.Now(r)
	if token.LastUsedAt == nil || !token.LastUsedAt.Truncate(time.Second).Equal(now.Truncate(time.Second)) {
		if err := model.Update(r, token, db.Values{"last_used_at": now}); err != nil {
			return nil, err
		}
	}

	user, err := model.Find[models.User](r, token.UserID)

	return auth.Found(&user, err)
}

func current(r *web.Request) (*models.PersonalAccessToken, error) {
	tokenID, hashed, ok := parse(r.BearerToken())
	if !ok {
		return nil, nil
	}

	token, err := model.Query[models.PersonalAccessToken]().
		WhereEq("id", tokenID).
		WhereEq("token", hashed).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if token.ExpiresAt != nil && !token.ExpiresAt.After(date.Now(r)) {
		return nil, nil
	}

	return &token, nil
}

func parse(bearer string) (tokenID int64, hashed string, ok bool) {
	id, secret, found := strings.Cut(bearer, "|")
	if !found {
		return 0, "", false
	}

	tokenID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, "", false
	}

	return tokenID, hashOf(secret), true
}

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}
