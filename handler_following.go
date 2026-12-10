package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cmd command) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Println("- " + follow.FeedName)
	}

	return nil
}
