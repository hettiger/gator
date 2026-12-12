package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/hettiger/gator/internal/database"
	"github.com/lib/pq"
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

		now := time.Now()

		_, err := db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       rssItem.Title,
			Url:         rssItem.Link,
			Description: rssItem.Description,
			PublishedAt: tryParseRSSPublishedAt(rssItem.PubDate),
			FeedID:      feed.ID,
		})
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				continue // duplicate URL, ignore it
			}
			log.Default().Printf("create post failed: %v", err)
		}
	}

	return nil
}

var supportedRSSPublishedAtLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	time.RFC1123Z,
	time.RFC1123,
}

func tryParseRSSPublishedAt(p string) sql.NullTime {
	for _, layout := range supportedRSSPublishedAtLayouts {
		if t, err := time.Parse(layout, p); err == nil {
			return sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}
	}

	return sql.NullTime{}
}
