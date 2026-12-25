package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	pb "github.com/roarc/orin/api/go/agent/v1"
	"golang.org/x/net/html"
)

// Search only the explicitly submitted topic. Never follow result URLs or send notes.
func (p *Provider) search(ctx context.Context, topic string) ([]*pb.Source, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var req *http.Request
	if p.searchKey != "" {
		data, _ := json.Marshal(map[string]any{"q": topic, "num": 8})
		req, _ = http.NewRequestWithContext(ctx, "POST", "https://google.serper.dev/search", bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-KEY", p.searchKey)
	} else {
		req, _ = http.NewRequestWithContext(ctx, "GET", "https://en.wikipedia.org/w/rest.php/v1/search/page?limit=8&q="+url.QueryEscape(topic), nil)
	}
	req.Header.Set("User-Agent", "Orin/1.0 (local flashcard application)")
	failed := errors.New("No usable web results. Retry, or start a topic without web search.")
	res, err := p.client.Do(req)
	if err != nil {
		return nil, failed
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, failed
	}
	r := io.LimitReader(res.Body, 2<<20)
	var items []searchItem
	if p.searchKey != "" {
		var response struct{ Organic []searchItem }
		if json.NewDecoder(r).Decode(&response) != nil {
			return nil, failed
		}
		items = response.Organic
	} else {
		var response struct {
			Pages []struct{ Key, Title, Excerpt string }
		}
		if json.NewDecoder(r).Decode(&response) != nil {
			return nil, failed
		}
		for _, page := range response.Pages {
			if page.Key == "" {
				continue
			}
			var excerpt strings.Builder
			z := html.NewTokenizer(strings.NewReader(page.Excerpt))
			for token := z.Next(); token != html.ErrorToken; token = z.Next() {
				if token == html.TextToken {
					excerpt.Write(z.Text())
				}
			}
			items = append(items, searchItem{page.Title, "https://en.wikipedia.org/wiki/" + url.PathEscape(page.Key), excerpt.String()})
		}
	}
	var sources []*pb.Source
	for _, item := range items {
		link, err := url.Parse(item.Link)
		if err != nil || link.Hostname() == "" || link.User != nil || (link.Scheme != "https" && link.Scheme != "http") || len(item.Link) > 2048 || strings.TrimSpace(item.Snippet) == "" {
			continue
		}
		sources = append(sources, &pb.Source{Name: clip(item.Title, 150), Url: item.Link, Summary: clip(item.Snippet, 800)})
		if len(sources) == 8 {
			break
		}
	}
	if len(sources) == 0 {
		return nil, failed
	}
	return sources, nil
}

type searchItem struct{ Title, Link, Snippet string }
