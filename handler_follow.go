package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hettiger/gator/internal/database"
)

var ErrMissingFeedURLArg = errors.New("missing feed URL argument")

func handlerFollow(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return ErrMissingFeedURLArg
	}
	url := cmd.arguments[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	now := time.Now()

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		FeedID:    feed.ID,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("feed name: %s\nuser name: %s\n", feedFollow.FeedName, feedFollow.UserName)

	return nil
}
