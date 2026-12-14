package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("users.{user}.example-channel", func(r *web.Request, user *models.User) (bool, error) {
		return r.PathValue("user") == strconv.FormatInt(user.ID, 10), nil
	})
}
