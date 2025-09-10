package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chumaachike/gatorproject/internal/config"
	"github.com/chumaachike/gatorproject/internal/database"
	"github.com/google/uuid"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type commands struct {
	handlers map[string]func(*state, command) error
}

type command struct {
	name      string
	arguments []string
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) < 2 {
		return fmt.Errorf("requires name and url argument")
	}
	name, url := cmd.arguments[0], cmd.arguments[1]
	ctx := context.Background()
	feed, err := s.db.CreateFeed(ctx, database.CreateFeedParams{
		Name:   name,
		Url:    url,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed %w", err)
	}
	s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	pretty, err := json.MarshalIndent(feed, "", "  ")
	if err != nil {
		return fmt.Errorf("error converting feed into json %w", err)
	}
	fmt.Println(string(pretty))
	return nil

}

func handleUnfollow(s *state, cmd command, user database.User) error {
	ctx := context.Background()
	if len(cmd.arguments) < 1 {
		return fmt.Errorf("please pass a feed url to be deleted")
	}
	feed, err := s.db.GetFeedByURL(ctx, cmd.arguments[0])
	if err != nil {
		return err
	}
	err = s.db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("cannot delete feed %s from database: %w", feed.Name, err)
	}
	return nil
}
func handlerFollowing(s *state, cmd command, user database.User) error {
	ctx := context.Background()

	feeds, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("error fetching feeds followed by user: %w", err)
	}
	for _, feed := range feeds {
		fmt.Printf("- Feed Name: %s Username: %s \n", feed.FeedName, feed.UserName)
	}
	return nil
}
func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) < 1 {
		return fmt.Errorf("please pass in feed url to follow")
	}
	ctx := context.Background()
	url := cmd.arguments[0]
	feed, err := s.db.GetFeedByURL(ctx, url)
	if err != nil {
		return fmt.Errorf("cannot get feed with url %s: %w", url, err)
	}
	feed_follow, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("error following feed %w", err)
	}
	fmt.Printf("%s is following %s", feed_follow.UserName, feed_follow.FeedName)
	return nil

}

func handlerFeed(s *state, cmd command) error {
	ctx := context.Background()
	feeds, err := s.db.GetUserFeeds(ctx)
	if err != nil {
		return fmt.Errorf("error getting feeds %w", err)
	}

	for _, feed := range feeds {
		data, err := json.Marshal(database.GetUserFeedsRow(feed))
		if err != nil {
			return fmt.Errorf("error conveting feeds to json %w", err)
		}
		println(string(data))
	}
	return nil
}

func handleragg(s *state, cmd command) error {
	if len(cmd.arguments) < 1 || len(cmd.arguments) > 2 {
		return fmt.Errorf("usage: %v <time_between_reqs>", cmd.name)
	}
	timeBetweenRequests, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return fmt.Errorf("could not convert time between duration to duration")
	}
	log.Printf("Collecting feeds every %s...", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("login handler expects username")
	}
	ctx := context.Background()
	user, err := s.db.GetUser(ctx, cmd.arguments[0])
	if err != nil {
		return fmt.Errorf("could not get user from database")
	}
	err = config.SetUser(user.Name, s.cfg)
	if err != nil {
		return err
	}
	fmt.Printf("Username set to %s \n", cmd.arguments[0])
	return nil
}

func handlerUsers(s *state, cmd command) error {
	ctx := context.Background()
	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("could not get all users from database")
	}

	for _, user := range users {
		line := "* " + user.Name
		if s.cfg.CurrentUsername == user.Name {
			line += " (current)"
		}
		fmt.Println(line)
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	ctx := context.Background()
	err := s.db.DeleteAllUsers(ctx)
	if err != nil {
		return fmt.Errorf("can't reset user table")
	}
	fmt.Println("user table reseted")
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	ctx := context.Background()
	limit := 2
	if len(cmd.arguments) > 0 && cmd.arguments[0] != "" {
		if v, err := strconv.Atoi(cmd.arguments[0]); err == nil {
			limit = v
		}
	}

	posts, err := s.db.GetPostsForUser(ctx, database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("can't retrive posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("Title: %s \n", post.Title)
		fmt.Printf("Descriptio: %s \n", StripHTML(post.Description))
	}
	return nil
}

func StripHTML(s string) string {
	tagRe := regexp.MustCompile(`(?s)<[^>]*>`)

	if s == "" {
		return ""
	}
	s = html.UnescapeString(s)        // turn &lt;p&gt; into <p>
	s = tagRe.ReplaceAllString(s, "") // remove all tags
	return strings.TrimSpace(s)
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("please provide a name to be registered")
	}

	ctx := context.Background()
	username := cmd.arguments[0]

	user, err := s.db.GetUser(ctx, username)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("could not check for user: %w", err)
		}
		// user not found → continue
	} else {
		return fmt.Errorf("user already exists: %s", user.Name)
	}

	newUser, err := s.db.CreateUser(ctx, database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	})
	if err != nil {
		return fmt.Errorf("user not created: %w", err)
	}

	if err := config.SetUser(username, s.cfg); err != nil {
		return fmt.Errorf("could not update config: %w", err)
	}

	fmt.Printf("User was created: %s\n", newUser.Name)
	return nil
}

func (c *commands) run(s *state, cmd command) error {
	command, ok := c.handlers[cmd.name]
	if !ok {
		return errors.New("command does not exits")
	}
	return command(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}
