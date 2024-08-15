package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	// Parse command line flags
	url := flag.String("url", "", "URL to scrape (required)")
	selector := flag.String("selector", "", "CSS selector to extract elements")
	output := flag.String("output", "output.txt", "Output file name")
	flag.Parse()

	// Validate required flags
	if *url == "" {
		fmt.Println("Error: URL is required")
		flag.Usage()
		os.Exit(1)
	}

	// Create scraper instance
	scraper := NewScraper()

	// Perform scraping
	fmt.Printf("Scraping URL: %s\n", *url)
	
	var results []string
	if *selector != "" {
		fmt.Printf("Using selector: %s\n", *selector)
		results, _ = scraper.ScrapeWithSelector(*url, *selector)
	} else {
		results, _ = scraper.ScrapeText(*url)
	}

	// Save results
	if len(results) > 0 {
		err := saveToFile(*output, results)
		if err != nil {
			log.Fatalf("Error saving results: %v", err)
		}
		fmt.Printf("Results saved to: %s\n", *output)
		fmt.Printf("Extracted %d items\n", len(results))
	} else {
		fmt.Println("No data extracted")
	}
}

// saveToFile writes results to a file
func saveToFile(filename string, data []string) error {
	content := strings.Join(data, "\n")
	return os.WriteFile(filename, []byte(content), 0644)
}