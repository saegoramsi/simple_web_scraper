package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

// Scraper handles web scraping operations
type Scraper struct {
	client *http.Client
}

// NewScraper creates a new Scraper instance
func NewScraper() *Scraper {
	return &Scraper{
		client: &http.Client{},
	}
}

// ScrapeText extracts all text content from a webpage
func (s *Scraper) ScrapeText(url string) ([]string, error) {
	htmlContent, err := s.fetchHTML(url)
	if err != nil {
		return nil, err
	}

	return s.extractText(htmlContent), nil
}

// ScrapeWithSelector extracts elements matching CSS selector
func (s *Scraper) ScrapeWithSelector(url, selector string) ([]string, error) {
	htmlContent, err := s.fetchHTML(url)
	if err != nil {
		return nil, err
	}

	// For simplicity, this handles basic tag selection
	// In a real implementation, you'd use a proper CSS selector library
	return s.extractByTag(htmlContent, selector), nil
}

// fetchHTML retrieves HTML content from URL
func (s *Scraper) fetchHTML(url string) (string, error) {
	resp, err := s.client.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP error: %s", resp.Status)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %v", err)
	}

	var sb strings.Builder
	s.renderNode(&sb, doc)
	return sb.String(), nil
}

// renderNode converts HTML node to string
func (s *Scraper) renderNode(sb *strings.Builder, n *html.Node) {
	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text != "" {
			sb.WriteString(text)
			sb.WriteString(" ")
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		s.renderNode(sb, c)
	}
}

// extractText extracts all text content from HTML
func (s *Scraper) extractText(htmlContent string) []string {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		log.Printf("Error parsing HTML: %v", err)
		return nil
	}

	var texts []string
	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.TextNode {
			text := strings.TrimSpace(n.Data)
			if text != "" && !isScriptOrStyle(n.Parent) {
				texts = append(texts, text)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}
	extract(doc)
	return texts
}

// extractByTag extracts content by HTML tag
func (s *Scraper) extractByTag(htmlContent, tag string) []string {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		log.Printf("Error parsing HTML: %v", err)
		return nil
	}

	var elements []string
	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == tag {
			var sb strings.Builder
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				s.renderNode(&sb, c)
			}
			text := strings.TrimSpace(sb.String())
			if text != "" {
				elements = append(elements, text)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}
	extract(doc)
	return elements
}

// isScriptOrStyle checks if node is script or style tag
func isScriptOrStyle(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	return n.Data == "script" || n.Data == "style"
}