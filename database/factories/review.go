package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Review = factory.New(func(fake *factory.Faker) models.Review {
	return models.Review{
		Name:      new(fake.Name()),
		Rating:    int64(fake.Number(1, 5)),
		Comment:   new(fake.Paragraph()),
		IPAddress: fake.IPv4(),
	}
}).For("recipe", Recipe)
