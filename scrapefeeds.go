package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/chumaachike/gatorproject/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func scrapeFeeds(s *state) {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		log.Printf("get next feed: %v", err)
		return
	}

	rssFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		log.Printf("fetch feed %s: %v", feed.Url, err)
		return
	}

	for _, it := range rssFeed.Channel.Item {
		pub := parsePubDateNullable(it.PubDate) // sql.NullTime

		_, err := s.db.CreatePost(ctx, database.CreatePostParams{
			ID:          uuid.New(),
			Title:       strings.TrimSpace(it.Title),
			Url:         strings.TrimSpace(it.Link),
			Description: strings.TrimSpace(it.Description),
			PublishedAt: pub, // sql.NullTime{Time: t, Valid: true} or {Valid:false}
			FeedID:      feed.ID,
		})
		if err != nil {
			// If URL is UNIQUE, skip duplicates quietly
			var pgErr *pq.Error
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
				log.Printf("duplicate url, skipping: %s", it.Link)
				continue
			}
			log.Printf("create post failed (url=%s): %v", it.Link, err)
			continue
		}
	}

	// mark fetched only after successful processing
	if err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		log.Printf("mark feed fetched: %v", err)
	}
}

// Tries common RSS/Atom date formats and returns sql.NullTime
func parsePubDateNullable(s string) sql.NullTime {
	s = strings.TrimSpace(s)
	if s == "" {
		return sql.NullTime{Valid: false}
	}
	layouts := []string{
		time.RFC1123Z,               // "Mon, 02 Jan 2006 15:04:05 -0700"
		time.RFC1123,                // "Mon, 02 Jan 2006 15:04:05 MST"
		time.RFC822Z,                // "02 Jan 06 15:04 -0700"
		time.RFC822,                 // "02 Jan 06 15:04 MST"
		time.RFC3339,                // Atom/ISO8601
		"02 Jan 2006 15:04:05",      // your original (no tz)
		"Mon, 02 Jan 2006 15:04:05", // no tz name/offset
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{Valid: false} // will insert NULL if your SQL takes a param
}
