package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sabelyn/gator/internal/database"
)

func HandlerLogin(s *State, c Command) error {
	if len(c.Args) == 0 {
		return fmt.Errorf("Username is required.")
	}

	username := c.Args[0]
	user, err := s.Db.GetUser(context.Background(), username)
	if err != nil {
		return err
	}

	err = s.Config.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Println("User", username, "logged in successfully")
	return nil
}

func HandlerRegister(s *State, c Command) error {
	if len(c.Args) == 0 {
		return fmt.Errorf("Username is required to register.")
}

params := database.CreateUserParams{
	ID: uuid.New(),
	Name: c.Args[0],
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
}

user, err := s.Db.CreateUser(context.Background(), params)
if err != nil {
	return err
}

err = s.Config.SetUser(user.Name)
if err != nil {
	return err
}

fmt.Println(user)
return nil
}
