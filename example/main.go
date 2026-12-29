package main

import (
	"context"
	"fmt"
	"log"
	"os"

	shortzy "github.com/akshaychand08/shortzy.go"
)

func main() {
	c := shortzy.New(os.Getenv("SHORTENER_API"), os.Getenv("SHORTENER_SITE"))
	link, err := c.Convert(context.Background(), "https://example.com/", "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link)
}
