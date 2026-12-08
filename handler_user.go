package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hettiger/gator/internal/database"
)

var errMissingUsername = errors.New("username is required")

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errMissingUsername
	}
	username := cmd.arguments[0]

	now := time.Now()

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      username,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)

	fmt.Println(user)

	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errMissingUsername
	}
	username := cmd.arguments[0]

	user, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)

	fmt.Printf("user has been set to %q\n", username)

	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, u := range users {
		marker := ""

		if s.cfg.CurrentUserName == u.Name {
			marker = " (current)"
		}

		fmt.Printf("* %s%s\n", u.Name, marker)
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	return s.db.TruncateUsers(context.Background())
}
