package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hettiger/gator/internal/database"
)

var (
	ErrMissingFeedName = errors.New("missing feed name")
	ErrMissingFeedURL  = errors.New("missing feed URL")
)

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return ErrMissingFeedName
	}
	feedName := cmd.arguments[0]

	if len(cmd.arguments) != 2 {
		return ErrMissingFeedURL
	}
	feedURL := cmd.arguments[1]

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	now := time.Now()

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      feedName,
		Url:       feedURL,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	if _, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	}); err != nil {
		return err
	}

	fmt.Println(feed)

	return nil
}
