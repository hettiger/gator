package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/hettiger/gator/internal/database"
)

var (
	ErrMissingTimeBetweenReqsArg = errors.New("missing time between requests argument")
	ErrInvalidTimeBetweenReqsArg = errors.New("invalid time between requests argument")
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return ErrMissingTimeBetweenReqsArg
	}
	timeBetweenReqs, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTimeBetweenReqsArg, err)
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenReqs)

	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		if err := scrapeFeeds(s.db); err != nil {
			log.Default().Printf("Failed to fetch feed: %v", err)
		}
	}
}

func scrapeFeeds(db *database.Queries) error {
	feed, err := db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	feed, err = db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID:        feed.ID,
		FetchedAt: time.Now(),
	})
	if err != nil {
		return err
	}

	fmt.Println("Fetching RSS feed: " + feed.Url)
	rssFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, rssItem := range rssFeed.Channel.Item {
		fmt.Println("- " + rssItem.Title)
	}

	return nil
}
