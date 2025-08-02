package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// GITHUB_API is the endpoint to search for Go repositories on GitHub.
const GITHUB_API = "https://api.github.com/search/repositories?q=language:go&per_page=100"

// Repository represents a single repository from the GitHub API response.
type Repository struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"html_url"`
}

// GitHubResponse represents the overall JSON structure of the GitHub API response.
type GitHubResponse struct {
	TotalCount       int          `json:"total_count"`
	IncompleteResult bool         `json:"incomplete_results"`
	Items            []Repository `json:"items"`
}

func main() {
	// Create or truncate the README.md file.
	file, err := os.Create("README.md")
	if err != nil {
		log.Fatalf("Error encountered while creating file: %v", err)
	}
	defer file.Close()

	// Write static header content.
	// We use fmt.Fprintf to write formatted strings directly to the file.
	fmt.Fprintf(file, "# Tools created in Go :gopher: \n\n")
	fmt.Fprintf(file, "This README is a dynamic list of popular Go projects fetched from the GitHub API.\n\n")
	fmt.Fprintf(file, "Inspired by the 'rusty-alternatives' project.\n\n")

	// Make the HTTP GET request to the GitHub API.
	resp, err := http.Get(GITHUB_API)
	if err != nil {
		log.Fatalf("Error making HTTP request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("GitHub API returned non-200 status: %s", resp.Status)
	}

	// Decode the JSON response body into our Go structs.
	var githubResponse GitHubResponse
	err = json.NewDecoder(resp.Body).Decode(&githubResponse)
	if err != nil {
		log.Fatalf("Error decoding JSON response: %v", err)
	}

	// Write the total repository count to the file.
	fmt.Fprintf(file, "Total repositories created in Go: %d\n\n", githubResponse.TotalCount)

	// Iterate over the repositories and write them to the file.
	// The format is a Markdown list item: - [name](url) - description
	for _, item := range githubResponse.Items {
		// A check for empty description to prevent a panic.
		description := item.Description
		if description == "" {
			description = "No description provided."
		}
		fmt.Fprintf(file, "- [%s](%s) - %s\n", item.Name, item.URL, description)
	}

	// Write final static content (License and Acknowledgments).
	fmt.Fprintf(file, "\n\n## License\n\n")
	fmt.Fprintf(file, "This project is licensed under the MIT License - see the [LICENSE.md](LICENSE.md) file for details\n\n")
	fmt.Fprintf(file, "## Acknowledgments\n\n")
	fmt.Fprintf(file, "- [GitHub](https://github.com)\n")
	fmt.Fprintf(file, "- [Go Language](https://golang.org)\n\n")

	// Add a timestamp to the end of the file.
	now := time.Now().Format("02-01-2006 15:04:05")
	fmt.Fprintf(file, "##### _Last Run on %s_", now)

	log.Println("README.md file generated successfully.")
}
