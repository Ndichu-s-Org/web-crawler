package crawler

import (
	"context"
	"fmt"
	"net/url"
	"sync"
)

// Config holds the settings for a crawl run.
type Config struct {
	MaxDepth     int
	MaxWorkers   int
	SameHostOnly bool
	StartHost    string
}

// Crawler manages the concurrent crawl.
type Crawler struct {
	config    Config
	visited   map[string]bool
	mu        sync.Mutex
	wg        sync.WaitGroup
	semaphore chan struct{}
	Results   []PageResult
}

// New creates and returns a new Crawler with the given config.
func New(config Config) *Crawler {
	return &Crawler{
		visited:   make(map[string]bool),
		semaphore: make(chan struct{}, config.MaxWorkers),
		config:    config,
	}
}

// Run starts the crawl from the given URL and blocks until
// all goroutines complete or the context is cancelled.
func (c *Crawler) Run(ctx context.Context, startURL string) {
	c.wg.Add(1)
	go c.crawl(ctx, startURL, 0)
	c.wg.Wait()
}

// crawl is the recursive core — runs inside a goroutine per URL.
func (c *Crawler) crawl(ctx context.Context, rawURL string, depth int) {
	defer c.wg.Done()

	// stop if context timed out
	select {
	case <-ctx.Done():
		return
	default:
	}

	// stop if we have hit the depth limit
	if depth > c.config.MaxDepth {
		return
	}

	// check and mark visited atomically
	c.mu.Lock()
	if c.visited[rawURL] {
		c.mu.Unlock()
		return
	}
	c.visited[rawURL] = true
	c.mu.Unlock()

	// acquire semaphore — blocks if MaxWorkers goroutines are fetching
	c.semaphore <- struct{}{}
	defer func() { <-c.semaphore }()

	fmt.Printf("  [depth %d] %s\n", depth, rawURL)

	links, statusCode, err := fetchLinks(rawURL)

	// record result safely
	c.mu.Lock()
	c.Results = append(c.Results, PageResult{
		URL:        rawURL,
		StatusCode: statusCode,
		LinkCount:  len(links),
		Depth:      depth,
		Err:        err,
	})
	c.mu.Unlock()

	if err != nil {
		fmt.Printf("  ✖ error: %s\n", err)
		return
	}

	// fan out — launch a goroutine for each link
	for _, link := range links {
		if c.config.SameHostOnly && !isSameHost(link, c.config.StartHost) {
			continue
		}

		c.wg.Add(1)
		go c.crawl(ctx, link, depth+1)
	}
}

// isSameHost returns true if rawURL has the same host as host.
func isSameHost(rawURL, host string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return parsed.Host == host
}