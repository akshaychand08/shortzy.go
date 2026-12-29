// Package shortzy AdLinkFly aur uske jaisi URL shortener sites ka Go client hai.
package shortzy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// DefaultSite tab use hoti hai jab site khali ho.
const DefaultSite = "droplink.co"

const workers = 5 // ek saath kitni requests

var links = regexp.MustCompile(`https?://[^\s<>"]+`)

// Client ek shortener site aur API key ke liye.
type Client struct {
	Key  string
	Site string
	HTTP *http.Client
}

// New client banata hai. site jaise "gplinks.in".
func New(key, site string) *Client {
	site = strings.TrimPrefix(strings.TrimPrefix(site, "https://"), "http://")
	site = strings.Trim(site, "/")
	if site == "" {
		site = DefaultSite
	}
	return &Client{Key: key, Site: site, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// Convert link ko short karta hai. alias khali chhod sakte hain.
func (c *Client) Convert(ctx context.Context, long, alias string) (string, error) {
	q := url.Values{"api": {c.Key}, "url": {long}}
	if alias != "" {
		q.Set("alias", alias)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+c.Site+"/api?"+q.Encode(), nil)
	if err != nil {
		return "", errors.New("shortzy: galat site name")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		// Error me API key wala URL hota hai, use hata do.
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return "", fmt.Errorf("shortzy: %w", err)
	}
	defer res.Body.Close()

	var out struct {
		Status  string          `json:"status"`
		Short   string          `json:"shortenedUrl"`
		Message json.RawMessage `json:"message"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("shortzy: HTTP %d, JSON nahi mila", res.StatusCode)
	}
	if out.Status != "success" || out.Short == "" {
		return "", fmt.Errorf("shortzy: %s", out.Message)
	}
	return out.Short, nil
}

// QuickLink API call ke bina quick link banata hai.
// Dhyan rahe: is link me aapki API key dikhti hai.
func (c *Client) QuickLink(long string) string {
	q := url.Values{"api": {c.Key}, "url": {long}}
	return "https://" + c.Site + "/st?" + q.Encode()
}

// BulkConvert kai links short karta hai, order same rehta hai.
// Jo link fail ho uski jagah original link aata hai aur error milta hai.
func (c *Client) BulkConvert(ctx context.Context, urls []string) ([]string, error) {
	out := make([]string, len(urls))
	errs := make([]error, len(urls))
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, long := range urls {
		slots <- struct{}{}
		wg.Add(1)
		go func(i int, long string) {
			defer func() { <-slots; wg.Done() }()
			short, err := c.Convert(ctx, long, "")
			if err != nil {
				short, errs[i] = long, err
			}
			out[i] = short
		}(i, long)
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

// ConvertText text ke saare links ko short link se badal deta hai.
func (c *Client) ConvertText(ctx context.Context, text string) (string, error) {
	found := links.FindAllString(text, -1)
	short, err := c.BulkConvert(ctx, found)
	i := 0
	return links.ReplaceAllStringFunc(text, func(string) string {
		i++
		return short[i-1]
	}), err
}
