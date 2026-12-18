package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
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
	PubDate     string `xml:"pubDate"`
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

	feed, err := FetchFeed(context.Background(), next.Url)
	if err != nil {
		return err;
	}

	fmt.Println(feed.Channel.Title)
	for _, item := range feed.Channel.Items {
		fmt.Println("* ", item.Title)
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
