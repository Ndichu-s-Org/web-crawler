package main

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"webcrawler/crawler"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func readInt(prompt string, defaultVal int) int {
	input := readLine(prompt)
	if input == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(input)
	if err != nil || n < 1 {
		fmt.Printf("  Invalid input, using default: %d\n", defaultVal)
		return defaultVal
	}
	return n
}

func printHeader() {
	fmt.Println()
	fmt.Println("┌──────────────────────────────────────────┐")
	fmt.Println("│           Concurrent Web Crawler         │")
	fmt.Println("└──────────────────────────────────────────┘")
	fmt.Println()
}

func printResults(results []crawler.PageResult, elapsed time.Duration) {
	fmt.Println()
	fmt.Println("┌──────────────────────────────────────────┐")
	fmt.Println("│                 Crawl Summary            │")
	fmt.Println("└──────────────────────────────────────────┘")
	fmt.Println()

	success := 0
	failed  := 0
	totalLinks := 0

	for _, r := range results {
		if r.Err != nil {
			failed++
		} else {
			success++
			totalLinks += r.LinkCount
		}
	}

	fmt.Printf("  Pages crawled:    %d\n", len(results))
	fmt.Printf("  Successful:       %d\n", success)
	fmt.Printf("  Failed:           %d\n", failed)
	fmt.Printf("  Total links found %d\n", totalLinks)
	fmt.Printf("  Time taken:       %s\n", elapsed.Round(time.Millisecond))
	fmt.Println()

	// print failed pages if any
	if failed > 0 {
		fmt.Println("  Failed pages:")
		for _, r := range results {
			if r.Err != nil {
				fmt.Printf("  ✖ [depth %d] %s\n", r.Depth, r.URL)
				fmt.Printf("    %s\n", r.Err)
			}
		}
		fmt.Println()
	}

	// print successful pages grouped by depth
	fmt.Println("  Crawled pages:")
	fmt.Printf(
		"  %-5s %-6s %-8s %s\n",
		"Depth", "Status", "Links", "URL",
	)
	fmt.Println("  " + strings.Repeat("─", 70))

	for _, r := range results {
		if r.Err == nil {
			fmt.Printf(
				"  %-5d %-6d %-8d %s\n",
				r.Depth,
				r.StatusCode,
				r.LinkCount,
				r.URL,
			)
		}
	}
	fmt.Println()
}

func getStartURL() string {
	for {
		raw := readLine("  Start URL: ")
		if raw == "" {
			fmt.Println("  ✖ Please enter a URL.")
			continue
		}

		// add https if no scheme given
		if !strings.HasPrefix(raw, "http://") &&
			!strings.HasPrefix(raw, "https://") {
			raw = "https://" + raw
		}

		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" {
			fmt.Println("  ✖ That doesn't look like a valid URL. Try again.")
			continue
		}

		return raw
	}
}

func main() {
	printHeader()

	fmt.Println("  Configure your crawl:")
	fmt.Println()

	startURL := getStartURL()

	depth   := readInt("  Max depth   (default 2): ", 2)
	workers := readInt("  Max workers (default 5): ", 5)
	timeoutSecs := readInt("  Timeout in seconds (default 30): ", 30)

	sameHostInput := readLine("  Stay on same host? (y/n, default y): ")
	sameHostOnly := sameHostInput != "n" && sameHostInput != "no"

	parsed, _ := url.Parse(startURL)

	config := crawler.Config{
		MaxDepth:     depth,
		MaxWorkers:   workers,
		SameHostOnly: sameHostOnly,
		StartHost:    parsed.Host,
	}

	fmt.Println()
	fmt.Println("─────────────────────────────────────────────")
	fmt.Printf("  Starting crawl of %s\n", startURL)
	fmt.Printf("  Depth: %d  |  Workers: %d  |  Timeout: %ds\n",
		depth, workers, timeoutSecs)
	if sameHostOnly {
		fmt.Printf("  Staying on host: %s\n", parsed.Host)
	}
	fmt.Println("─────────────────────────────────────────────")
	fmt.Println()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(timeoutSecs)*time.Second,
	)
	defer cancel()

	c := crawler.New(config)

	start := time.Now()
	c.Run(ctx, startURL)
	elapsed := time.Since(start)

	if ctx.Err() != nil {
		fmt.Println("\n  ⚠ Crawl timed out — partial results below.")
	}

	printResults(c.Results, elapsed)
}