package analyzer

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// linkCheckJob represents a job for the worker pool.
type linkCheckJob struct {
	link string
	url  *url.URL
}

// linkCheckResult represents the outcome of a link check.
type linkCheckResult struct {
	link         string
	isInternal   bool
	isAccessible bool
}

// CheckLinks uses a worker pool to concurrently check link accessibility.
func (a *Analyzer) CheckLinks(ctx context.Context, baseURL *url.URL, links []string) (int, int, int) {
	numWorkers := a.config.LinkCheckConcurrency // concurency number from global config
	jobs := make(chan linkCheckJob, len(links))
	results := make(chan linkCheckResult, len(links))

	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go linkCheckerWorker(ctx, jobs, results, &wg)
	}

	for _, link := range links {
		jobs <- linkCheckJob{link: link, url: baseURL}
	}
	close(jobs)

	wg.Wait()
	close(results)

	// Process results
	internal, external, inaccessible := 0, 0, 0
	for result := range results {
		if result.isInternal {
			internal++
		} else {
			external++
		}
		if !result.isAccessible {
			inaccessible++
		}
	}

	return internal, external, inaccessible
}

// linkCheckerWorker is a goroutine that processes link check jobs.
func linkCheckerWorker(ctx context.Context, jobs <-chan linkCheckJob, results chan<- linkCheckResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		isInternal := isInternalLink(job.url, job.link)
		isAccessible := checkLinkAccessibility(ctx, job.link)
		results <- linkCheckResult{link: job.link, isInternal: isInternal, isAccessible: isAccessible}
	}
}

// checkLinkAccessibility performs a HEAD request to check if a link is accessible.
func checkLinkAccessibility(ctx context.Context, link string) bool {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	// Try HEAD first
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, link, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			return true
		}
	}

	// If HEAD fails or is rejected, try GET
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return false
	}
	resp, err = client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 400
}

// isInternalLink checks if a link is internal to the given base URL.
func isInternalLink(baseURL *url.URL, link string) bool {
	target, err := url.Parse(link)
	if err != nil {
		return false
	}

	// Resolve the link against the base URL
	resolvedURL := baseURL.ResolveReference(target)

	// Normalize the hostnames by removing the "www." prefix
	normalizedBaseHost := normalizeHost(baseURL.Host)
	normalizedResolvedHost := normalizeHost(resolvedURL.Host)

	// Compare the normalized hostnames
	return normalizedBaseHost == normalizedResolvedHost
}

// normalizeHost removes the "www." prefix from a hostname if it exists.
func normalizeHost(host string) string {
	return strings.TrimPrefix(host, "www.")
}
