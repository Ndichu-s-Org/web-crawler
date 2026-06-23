package crawler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

//PageResult holds the outcome of crawling a single page

type PageResult struct {
	URL string
	StatusCode int
	LinkCount int
	Depth int
	Err error
}


//fetchLinks fetches a url and returns all links found on the page
//it also returns the http status code and any error encounterd

func fetchLinks(rawURL string) ([]string, int, error) {

	client := &http.Client{

		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(rawURL)

	if err != nil {
		return nil, 0, fmt.Errorf("fetch %s: %w", rawURL, err)
	}

	defer resp.Body.Close()


	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf(
			"fetch %s: status %d",
			rawURL,
			resp.StatusCode,
		)
	}

	links, err := extractLinks(resp, rawURL)

	if err != nil {

		return nil, resp.StatusCode, err
	}

	return links, resp.StatusCode, nil


}



func extractLinks(resp  *http.Response, baseURL string) ([]string, error) {
	
	base, err := url.Parse(baseURL)

	if err != nil {
		
		return  nil, fmt.Errorf("parse html: %w", err)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}

	var links []string

	seen := make(map[string]bool)

	//walk recursiverly visits every node in the HTML tree

	var walk func(*html.Node)

	walk = func(n *html.Node) {

		if n.Type == html.ElementNode && n.Data == "a" {
			
			for _, attr := range n.Attr {

				if attr.Key != "href" {
					
					continue
				}

				link, err := resolveLink(base, attr.Val)

				if err != nil {

					continue
				}

				//deduplicate links on the same page

				if !seen[link] {
					
					seen[link] = true

					links = append(links, link)
				}

			}
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			
			walk(child)
		}
	}

	walk(doc)

	return links, nil
}



//resolveLink turns a raw href value into a full absolute url.
//it skips fragments, mailto links, javascrip, and non-http schemes.

func resolveLink(base *url.URL, href string) (string, error) {

	href = strings.TrimSpace(href)

	//skips empty fragments, mailto, javascript

	if href == "" ||
		
		strings.HasPrefix(href, "#") ||

		strings.HasPrefix(href, "mailto:") ||

		strings.HasPrefix(href, "javascript:")  {
			
			return "", fmt.Errorf("skip: %s", href) 
		}

		parsed, err := url.Parse(href)

		if err != nil {
			return " ", fmt.Errorf("parse href: %w", err)
		}

		resolved := base.ResolveReference(parsed)

		//only follow http and https

		if resolved.Scheme != "http" && resolved.Scheme  != "https" {
			
			return "", fmt.Errorf("skip scheme: %s", resolved.Scheme)
		}

		//strip fragments from the final URL
		resolved.Fragment = ""

		return resolved.String(), nil
}