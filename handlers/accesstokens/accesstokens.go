package accesstokens

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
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
	if isNotFound(err) {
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
	token, err := current(r)
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	if err := model.Delete(r, token); err != nil {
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

	if err := model.Update(r, token, db.Values{"last_used_at": time.Now()}); err != nil {
		return nil, err
	}

	user, err := model.Find[models.User](r, token.UserID)

	return auth.Found(&user, err)
}

func current(r *web.Request) (*models.PersonalAccessToken, error) {
	id, secret, found := strings.Cut(r.BearerToken(), "|")
	if !found {
		return nil, nil
	}
	tokenID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, nil
	}

	token, err := model.Query[models.PersonalAccessToken]().
		WhereEq("id", tokenID).
		WhereEq("token", hashOf(secret)).
		First(r)
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if token.ExpiresAt != nil && token.ExpiresAt.Before(time.Now()) {
		return nil, nil
	}

	return &token, nil
}

func hashOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}

func isNotFound(err error) bool {
	var notFound *db.NotFoundError

	return errors.As(err, &notFound)
}
