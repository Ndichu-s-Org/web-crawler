# Concurrent Web Crawler

A command-line web crawler written in Go that concurrently fetches pages, extracts links, and follows them up to a configurable depth — all using goroutines, channels, and synchronisation primitives.

Built as a learning project focused on **Go concurrency: goroutines, WaitGroups, Mutexes, semaphores via buffered channels, and context cancellation**.

---

## Features

- Concurrent crawling using goroutines — fans out across every link found
- Thread-safe visited tracking with `sync.Mutex`
- Configurable max depth, worker pool size, and timeout
- Automatic cancellation via `context.WithTimeout`
- Option to stay on the same host or follow external links
- Summary report: pages crawled, success/failure counts, links found, time taken
- Graceful handling of broken links, timeouts, and non-200 responses

---

## Project Structure

```
webcrawler/
├── go.mod
├── main.go                # CLI entry point — config, run, print results
└── crawler/
    ├── crawler.go         # Concurrency engine: goroutines, WaitGroup, Mutex, semaphore
    └── extractor.go       # HTTP fetching and HTML link extraction
```

The project is split by responsibility:

`extractor.go` knows how to fetch one page and pull links out of its HTML. It has no concurrency logic at all — it's a pure "give me a URL, get back a list of links" function.

`crawler.go` owns all the concurrency: the visited map, the WaitGroup, the semaphore, and the recursive goroutine fan-out. It calls into `extractor.go` for the actual network work.

`main.go` is the CLI — gathers configuration from the user, starts the crawl, and prints a formatted summary.

---

## Prerequisites

- [Go](https://golang.org/dl/) 1.18 or higher

Verify your installation:

```bash
go version
```

---

## Getting Started

**1. Clone or download the project**

```bash
git clone https://github.com/yourusername/webcrawler.git
cd webcrawler
```

**2. Install the HTML parsing dependency**

```bash
go mod tidy
```

This pulls in `golang.org/x/net/html`, an official Go sub-repository used for parsing HTML and extracting `<a href>` links.

**3. Run the crawler**

```bash
go run .
```

---

## Example Session

```
┌──────────────────────────────────────────┐
│           Concurrent Web Crawler         │
└──────────────────────────────────────────┘

  Configure your crawl:

  Start URL: https://example.com
  Max depth   (default 2): 1
  Max workers (default 5): 3
  Timeout in seconds (default 30): 15
  Stay on same host? (y/n, default y): y

─────────────────────────────────────────────
  Starting crawl of https://example.com
  Depth: 1  |  Workers: 3  |  Timeout: 15s
  Staying on host: example.com
─────────────────────────────────────────────

  [depth 0] https://example.com
  [depth 1] https://example.com/about
  [depth 1] https://example.com/contact

┌──────────────────────────────────────────┐
│                 Crawl Summary            │
└──────────────────────────────────────────┘

  Pages crawled:    3
  Successful:       3
  Failed:           0
  Total links found 7
  Time taken:       842ms

  Crawled pages:
  Depth Status Links    URL
  ──────────────────────────────────────────────────────────────────
  0     200    3        https://example.com
  1     200    2        https://example.com/about
  1     200    2        https://example.com/contact
```

---

## Configuration Options

| Setting | Default | Description |
|---|---|---|
| Start URL | — | The page to begin crawling from (https:// added automatically if omitted) |
| Max depth | 2 | How many link-hops away from the start URL to follow |
| Max workers | 5 | Maximum number of pages fetched concurrently |
| Timeout | 30s | Crawl is cancelled if it runs longer than this |
| Stay on same host | yes | If yes, links to other domains are skipped |

---

## How the Concurrency Works

### The fan-out model

Each page crawled spawns a new goroutine for every link it contains:

```
crawl(startURL, depth=0)
  ├── spawn goroutine: crawl(link1, depth=1)
  ├── spawn goroutine: crawl(link2, depth=1)
  └── spawn goroutine: crawl(link3, depth=1)
        ├── spawn goroutine: crawl(link4, depth=2)
        └── spawn goroutine: crawl(link5, depth=2)
```

This recursive fan-out is what makes the crawl concurrent — pages at the same depth are fetched in parallel rather than one after another.

### Coordination primitives used

| Tool | Purpose |
|---|---|
| `sync.WaitGroup` | Tracks how many crawl goroutines are still running. `Run()` blocks on `wg.Wait()` until every goroutine — including ones spawned by other goroutines — has finished. |
| `sync.Mutex` | Protects the shared `visited` map and `Results` slice from concurrent reads/writes, which would otherwise cause a data race. |
| Buffered channel (semaphore) | `make(chan struct{}, MaxWorkers)` caps how many goroutines can be actively fetching a page at once, regardless of how many have been spawned in total. |
| `context.WithTimeout` | Automatically cancels the entire crawl if it runs past the configured timeout. Checked at the start of every `crawl()` call via `select` on `ctx.Done()`. |

### Why the Mutex matters

Without locking, two goroutines could both check `visited[url]`, both see `false`, and both proceed to crawl the same page — wasting work and potentially double-counting results. Worse, concurrent map writes in Go without synchronisation can crash the program outright. The mutex makes the check-and-mark operation atomic.

### Why the semaphore matters

Without a cap, a page with 200 links would spawn 200 simultaneous HTTP requests instantly. The semaphore — a buffered channel used purely for its capacity — ensures only `MaxWorkers` requests are in flight at any moment, regardless of how many goroutines have been launched.

---

## Build a Binary

```bash
go build -o webcrawler .
./webcrawler
```

On Windows:

```bash
go build -o webcrawler.exe .
.\webcrawler.exe
```

---

## Good URLs to Test With

| URL | Suggested Depth | Notes |
|---|---|---|
| `https://example.com` | 1 | Minimal site, good first test |
| `https://go.dev` | 1 | Go's own website |
| `https://books.toscrape.com` | 2 | Built specifically for scraping practice |

Start with depth 1 or 2. A depth of 3+ on a large site can fan out to thousands of pages very quickly.

---

## What I Learned Building This

This project was built while learning Go's concurrency model. Key concepts practised:

- `go func()` to launch goroutines for concurrent work
- `sync.WaitGroup` — `Add(1)` before launching a goroutine, `defer wg.Done()` inside it, `wg.Wait()` to block until all complete
- `sync.Mutex` — `Lock()`/`Unlock()` to protect shared state from data races
- Buffered channels used as a semaphore to cap concurrency
- `context.WithTimeout` and `context.Done()` for cancellation
- `select` with a `default` case for non-blocking context checks
- Recursive goroutine fan-out as a concurrency pattern
- Why unsynchronised map access from multiple goroutines is dangerous
- Parsing HTML with `golang.org/x/net/html` and resolving relative URLs with `net/url`

---

## Possible Extensions

- [ ] Respect `robots.txt` before crawling a domain
- [ ] Add a `--depth` and `--workers` CLI flag instead of interactive prompts
- [ ] Export results to CSV or JSON
- [ ] Add a rate limiter per-domain instead of a global semaphore
- [ ] Detect and report redirect chains
- [ ] Add retry logic with exponential backoff for failed requests
- [ ] Write unit tests for `extractor.go` using `httptest.NewServer`

---

## License

MIT