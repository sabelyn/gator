package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sabelyn/gator/internal/database"
)

type RssFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Items        []RssItem `xml:"item"`
	} `xml:"channel"`
}

type RssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PublishedAt     string `xml:"pubDate"`
}

func ScrapeFeeds(s *State) error {
	next, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	err = s.Db.SetFeedAsFetched(context.Background(), next.ID)
	if err != nil {
		return err
	}

	fmt.Println("Fetching feed at", next.Url)
	feed, err := FetchFeed(context.Background(), next.Url)
	if err != nil {
		return err;
	}

	for _, item := range feed.Channel.Items {
		post := database.CreatePostParams{
			ID: uuid.New(),
			Title: item.Title,
			Description: item.Description,
			Url: item.Link,
			FeedID: next.ID,
		}
		t, ok := tryParseTime(item.PublishedAt)
		if ok {
			post.PublishedAt.Time = t
			post.PublishedAt.Valid = true
		}

		err := s.Db.CreatePost(context.Background(), post)
		if err != nil {
			fmt.Println(err)
		}
	}

	return nil
}

func FetchFeed(c context.Context, url string) (*RssFeed, error) {
	var feed *RssFeed = &RssFeed{}
	req, err := http.NewRequestWithContext(c, "GET", url, nil)
	if err != nil {
		return feed, err
	}

	req.Header.Set("User-Agent", "gator")
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return feed, err
	}

	defer resp.Body.Close()
	if resp.StatusCode > 299 {
		return feed, fmt.Errorf("Failed to fetch feed at %s: %s", url, resp.Status)
	}

	decoder := xml.NewDecoder(resp.Body)
	if err = decoder.Decode(feed); err != nil {
		return feed, err
	}

	unescape(feed)
	return feed, nil
}

func unescape(feed *RssFeed) {
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Items {
		item := &feed.Channel.Items[i]
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}
}

var layouts []string = []string{
	time.Layout,
	time.RubyDate   ,
	time.RFC1123    ,
	time.RFC1123Z   ,
	time.RFC3339    ,
	time.DateTime  ,
	time.DateOnly  ,
	"Mon, 2 Jan 2006 15:04:05 MST",
	"Mon, 2 Jan 2006 15:04:05 -0700",
}

func tryParseTime(s string) (time.Time, bool) {
	if len(s) == 0 {
		return time.Time{}, false
	}

	for _, l := range layouts {
		t, err := time.Parse(l, s)
		if err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}
