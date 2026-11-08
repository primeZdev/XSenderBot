package nitter

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

var instances = []string{
	"https://nitter.netbub.com",
	"https://nitter.net",
}

// Post is the normalized tweet payload.
type Post struct {
	ID     string
	Text   string
	Date   time.Time
	Link   string
	Author string
	Images []string
}

func FetchLatestPost(username string) (*Post, error) {
	log.Printf("[nitter] fetching latest post for %s", username)
	for _, instance := range instances {
		rssURL := fmt.Sprintf("%s/%s/rss", strings.TrimRight(instance, "/"), strings.TrimSpace(username))
		log.Printf("[nitter] trying instance=%s url=%s", instance, rssURL)
		feed, err := gofeed.NewParser().ParseURL(rssURL)
		if err != nil {
			log.Printf("[nitter] parse failed for %s on %s: %v", username, instance, err)
			continue
		}
		if feed == nil || len(feed.Items) == 0 {
			log.Printf("[nitter] no items for %s on %s", username, instance)
			continue
		}

		entry := feed.Items[0]
		text := entry.Title
		if idx := strings.Index(text, "on X:"); idx >= 0 {
			text = strings.TrimSpace(text[idx+len("on X:"):])
		}

		images := extractImages(entry.Description)
		if images == nil {
			images = []string{}
		}

		postDate := time.Now()
		if entry.PublishedParsed != nil {
			postDate = *entry.PublishedParsed
		}

		post := &Post{
			ID:     strings.TrimSpace(entry.GUID),
			Text:   text,
			Date:   postDate.UTC(),
			Link:   entry.Link,
			Author: username,
			Images: images,
		}
		log.Printf("[nitter] fetched post for %s => id=%s text=%q images=%d", username, post.ID, post.Text, len(post.Images))
		return post, nil
	}

	log.Printf("[nitter] no valid post found for %s from all instances", username)
	return nil, nil
}

func extractImages(description string) []string {
	if description == "" {
		return nil
	}

	re := regexp.MustCompile(`(?i)src=["']([^"']+)["']`)
	matches := re.FindAllStringSubmatch(description, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(matches))
	images := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		src := strings.TrimSpace(match[1])
		if src == "" {
			continue
		}

		var imageURL string
		switch {
		case strings.Contains(src, "media%2F"):
			parts := strings.Split(src, "media%2F")
			if len(parts) < 2 {
				continue
			}
			imageCode := strings.Split(parts[1], ".")[0]
			imageCode = strings.Split(imageCode, "?")[0]
			imageURL = fmt.Sprintf("https://pbs.twimg.com/media/%s?format=jpg&name=large", imageCode)
		case strings.Contains(src, "pbs.twimg.com/media/"):
			imageURL = src
		case strings.Contains(src, "/media/"):
			rem := strings.SplitN(src, "/media/", 2)[1]
			rem = strings.SplitN(rem, "?", 2)[0]
			rem = strings.SplitN(rem, "#", 2)[0]
			imageCode := strings.TrimSuffix(rem, ".jpg")
			imageCode = strings.TrimSuffix(imageCode, ".png")
			imageCode = strings.TrimSuffix(imageCode, ".jpeg")
			imageCode = strings.TrimSuffix(imageCode, ".webp")
			imageURL = fmt.Sprintf("https://pbs.twimg.com/media/%s?format=jpg&name=large", imageCode)
		default:
			continue
		}

		if imageURL == "" {
			continue
		}
		if _, exists := seen[imageURL]; exists {
			continue
		}
		seen[imageURL] = struct{}{}
		images = append(images, imageURL)
	}

	if len(images) == 0 {
		return nil
	}
	return images
}
