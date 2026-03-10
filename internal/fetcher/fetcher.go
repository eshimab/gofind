// vim: ts=2 sts=2 sw=2 et

package fetcher

import (
	"github.com/gocolly/colly/v2"
)

// PageData represents the extracted information from a webpage.
type PageData struct {
	Title string
	Links []string
}

// Fetch extracts data from the provided URL using Colly.
func Fetch(url string) (*PageData, error) {
	c := colly.NewCollector()
	data := &PageData{}

	// Extract page title
	c.OnHTML("title", func(e *colly.HTMLElement) {
		data.Title = e.Text
	})

	// Extract all links
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Attr("href")
		data.Links = append(data.Links, link)
	})

	err := c.Visit(url)
	if err != nil {
		return nil, err
	}

	return data, nil
}
