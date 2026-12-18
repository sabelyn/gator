package main

import (
	"context"

	"github.com/sabelyn/gator/internal/database"
)

func MiddlewareLoggedIn(handler func(*State, Command, database.User) error) func(s *State, c Command) error {
	return func(s *State, c Command) error {
	user, err := s.Db.GetUser(context.Background(), s.Config.CurrentUserName)
	if err != nil {
		return err
	}

	return handler(s, c, user)
}
}
