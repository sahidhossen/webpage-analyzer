package analyzer

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/sahidhossen/web-analyzer/internal/config"
	"github.com/sahidhossen/web-analyzer/internal/models"
)

// Analyzer is the core service for analyzing webpages.
type Analyzer struct {
	httpClient *http.Client
	logger     *slog.Logger
	config     *config.Config
}

type AnalyzerInterface interface {
	Analyze(ctx context.Context, url string) (*models.AnalysisResult, error)
	FetchHTML(ctx context.Context, baseUrl string) (*goquery.Document, error)
	CheckLinks(ctx context.Context, baseURL *url.URL, links []string) (int, int, int)
}

// NewAnalyzer creates and returns a new Analyzer instance.
func NewAnalyzer(logger *slog.Logger, cfg *config.Config) AnalyzerInterface {
	return &Analyzer{
		httpClient: &http.Client{Timeout: time.Duration(cfg.FetchTimeoutSeconds) * time.Second},
		logger:     logger,
		config:     cfg,
	}
}

// Analyze fetches and analyzes a webpage.
func (a *Analyzer) Analyze(ctx context.Context, rowUrl string) (*models.AnalysisResult, error) {
	parsed, err := url.Parse(rowUrl)

	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme: %s", parsed.Scheme)
	}

	baseUrl := rowUrl
	// parsenormalizeHost removes the "www." prefix from a hostname if it exists.
	if after, ok := strings.CutPrefix(parsed.Host, "www."); ok {
		parsed.Host = after
		baseUrl = parsed.String()
	}

	//Fetch url and get html document-contents
	doc, err := a.FetchHTML(ctx, baseUrl)

	if err != nil {
		return nil, err
	}

	// Start parsing data
	htmlContent, _ := doc.Html()
	version := detectHTMLVersion(htmlContent)

	// Page Title
	title := doc.Find("title").Text()

	// Search all headings
	headings := make(map[string]int)
	doc.Find("h1, h2, h3, h4, h5, h6").Each(func(i int, s *goquery.Selection) {
		headings[s.Nodes[0].Data]++
	})

	// Login Form
	hasLoginForm := detectLoginForm(doc)

	// Collect all links
	allLinks := make([]string, 0)
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists && href != "" && !strings.HasPrefix(href, "#") {
			allLinks = append(allLinks, href)
		}
	})

	// Check all linkes and their accessibility concurrently
	internal, external, inaccessible := a.CheckLinks(ctx, parsed, allLinks)

	return &models.AnalysisResult{
		URL:               rowUrl,
		HTMLVersion:       version,
		PageTitle:         title,
		Headings:          headings,
		InternalLinks:     internal,
		ExternalLinks:     external,
		InaccessibleLinks: inaccessible,
		HasLoginForm:      hasLoginForm,
		AllLinks:          allLinks,
	}, nil
}

// Detect HTML version to check all kind of html tag versions
func detectHTMLVersion(htmlContent string) string {
	limit := min(len(htmlContent), 2048)
	peek := strings.ToLower(htmlContent[:limit])

	if strings.Contains(peek, "<!doctype html>") {
		return "HTML5"
	}
	if strings.Contains(peek, "xhtml") || strings.Contains(peek, "xml") {
		return "XHTML"
	}
	if strings.Contains(peek, "html 4") || strings.Contains(peek, "doctype html public") {
		return "HTML4"
	}
	return "Unknown"
}

// Detect if there has any form with password or username fields
func detectLoginForm(doc *goquery.Document) bool {
	found := false
	doc.Find("form").EachWithBreak(func(i int, s *goquery.Selection) bool {
		hasPassword := false
		hasUserLike := false
		s.Find("input").Each(func(i int, in *goquery.Selection) {
			typ, _ := in.Attr("type")
			name, _ := in.Attr("name")
			typ = strings.ToLower(typ)
			name = strings.ToLower(name)
			if typ == "password" {
				hasPassword = true
			}
			if typ == "text" || strings.Contains(name, "username") || strings.Contains(name, "email") || strings.Contains(name, "login") {
				hasUserLike = true
			}
		})
		if hasPassword && hasUserLike {
			found = true
			return false
		}
		return true
	})
	return found
}
