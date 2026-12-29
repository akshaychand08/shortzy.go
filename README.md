# shortzy.go

AdLinkFly jaisi URL shortener sites ke liye unofficial Go client.
Idea: [kevinnadar22/shortzy](https://github.com/kevinnadar22/shortzy) (Python).

## Install

    go get github.com/akshaychand08/shortzy.go

## Use

```go
c := shortzy.New("API_KEY", "gplinks.in") // site "" ho to droplink.co
ctx := context.Background()

short, err := c.Convert(ctx, "https://example.com/", "")
list, err := c.BulkConvert(ctx, []string{"https://a.com", "https://b.com"})
text, err := c.ConvertText(ctx, "Movie: https://example.com/file")
quick := c.QuickLink("https://example.com/") // isme API key dikhti hai
```

## Test

    SHORTENER_API=key SHORTENER_SITE=gplinks.in go run ./example

## Retry aur fallback

```go
c.Retries = 3
c.Fallbacks = []shortzy.Fallback{{Site: "tnlink.in", Key: "DOOSRI_KEY"}}
```
