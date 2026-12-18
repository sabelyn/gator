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

func HandlerReset(s *State, c Command) error {
	err := s.Db.Reset(context.Background())
	if err != nil {
		return err
	}

	fmt.Println("All users deleted successfully")
	return nil
}

func HandlerUsers(s *State, c Command) error {
	users, err := s.Db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	currentUser := s.Config.CurrentUserName
	for _, user := range users {
		text := "* " + user.Name
		if currentUser == user.Name {
			text += " (current)"
		}
		fmt.Println(text)
	}

	return nil
}
