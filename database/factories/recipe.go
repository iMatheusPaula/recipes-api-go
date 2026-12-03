package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Recipe = factory.New(func(fake *factory.Faker) models.Recipe {
	return models.Recipe{
		Name:         fake.Sentence(),
		Description:  new(fake.Paragraph()),
		Ingredients:  fake.Paragraph(),
		Instructions: fake.Paragraph(),
	}
}).For("user", User)
