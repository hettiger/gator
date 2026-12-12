package main

import (
	"context"
	"fmt"

	"github.com/hettiger/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Println("- " + follow.FeedName)
	}

	return nil
}
