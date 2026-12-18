package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/sabelyn/gator/internal/database"
)

func HandlerAgg(s *State, c Command) error {
	if len(c.Args) < 1 {
		return fmt.Errorf("Provide an interval like '1m' or '1h'.")
	}

	dur, err := time.ParseDuration(c.Args[0])
	if err != nil {
		return err
	}

	fmt.Println("Collecting feeds every", dur)
	ticker := time.NewTicker(dur)
	for ; ; <- ticker.C {
		ScrapeFeeds(s)
	}
}

func HandlerAddFeed(s *State, c Command, user database.User) error {
	if len(c.Args) < 2 {
		return fmt.Errorf("Please provide a name and url for the feed.")
	}

	feedParams := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: c.Args[0],
		Url: c.Args[1],
		UserID: user.ID,
	}

	feed, err := s.Db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return err
	}

	fmt.Println(feed)

	err = HandlerFollow(s, Command{ Name: "follow", Args: []string{ feed.Url },}, user)
	if err != nil {
		return err
	}

	return nil
}

func HandlerListFeeds(s *State, c Command) error {
	feeds, err := s.Db.ListFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Println("*", feed.Name, feed.Url, "(" + feed.Username + ")")
	}

	return nil
}

func HandlerFollow(s *State, c Command, user database.User) error {
	if len(c.Args) < 1 {
		return fmt.Errorf("Provide a URL to the feed to follow.")
	}

	feed, err := s.Db.GetFeedByUrl(context.Background(), c.Args[0])
	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	}

	follow, err := s.Db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Println(follow.Username, "has successfully subscribed to", follow.Feedname)
	return nil
}

func HandlerFollowing(s *State, c Command, user database.User) error {
	follows, err := s.Db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Println("* ", follow.Feedname)
	}

	return nil
}

func HandlerUnfollow(s *State, c Command, user database.User) error {
	if len(c.Args) < 1 {
		return fmt.Errorf("Provide the url of the feed to unsubscribe from.")
	}

	feed, err := s.Db.GetFeedByUrl(context.Background(), c.Args[0])
	if err != nil {
		return err
	}

	params := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.Db.DeleteFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Println(user.Name, "has successfully unfollowed", feed.Name)
	return nil
}

func HandlerBrowse(s *State, c Command, user database.User) error {
	limit := 2
	if len(c.Args) > 0 {
		passedLimit, err := strconv.Atoi(c.Args[0])
		if err == nil {
			limit = passedLimit
		}
	}

	posts, err := s.Db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: int32(limit),
	})
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println(post.Title)
		fmt.Println(post.Description)
		fmt.Println("----------")
	}

	return nil
}
