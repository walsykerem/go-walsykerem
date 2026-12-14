package seeders

import (
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		return nil
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.Password = hashed
	})

	return err
}
