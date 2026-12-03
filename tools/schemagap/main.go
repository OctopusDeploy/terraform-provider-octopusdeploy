// Command schemagap compares the provider with an Octopus Server and reports what the server supports that the
// provider does not: resources it cannot manage, and properties its resources do not expose. Entries in
// schema-gaps.yaml mark what the provider deliberately leaves out.
//
// Run it from the repository root against a running server:
//
//	go run ./tools/schemagap -swagger http://localhost:18080/api/swagger.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	swagger := flag.String("swagger", "", "path or URL of the server's /api/swagger.json (required)")
	configPath := flag.String("config", "tools/schemagap/schema-gaps.yaml", "ignore file")
	providerDir := flag.String("provider-dir", "octopusdeploy_framework", "provider source directory, to locate resource files")
	markdownPath := flag.String("markdown", "schema-gaps.md", "Markdown report to write")
	jsonPath := flag.String("json", "schema-gaps.json", "JSON report to write")
	summaryPath := flag.String("summary", "", "short Markdown summary to write, such as $GITHUB_STEP_SUMMARY")
	commit := flag.String("commit", "", "provider commit shown in the report")
	flag.Parse()

	if err := run(*swagger, *configPath, *providerDir, *markdownPath, *jsonPath, *summaryPath, *commit); err != nil {
		fmt.Fprintln(os.Stderr, "schemagap:", err)
		os.Exit(1)
	}
}

func run(swagger, configPath, providerDir, markdownPath, jsonPath, summaryPath, commit string) error {
	if swagger == "" {
		return fmt.Errorf("-swagger is required")
	}
	content, err := readSwagger(swagger)
	if err != nil {
		return err
	}
	a, err := parseSwagger(content)
	if err != nil {
		return err
	}
	c, err := loadConfig(configPath)
	if err != nil {
		return err
	}
	resources, err := loadProviderResources(context.Background(), providerDir)
	if err != nil {
		return err
	}

	r := compare(a, resources, mappings, discriminators, c)

	if err := os.WriteFile(markdownPath, []byte(renderMarkdown(r, commit)), 0o644); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(jsonPath, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if summaryPath != "" {
		f, err := os.OpenFile(summaryPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		if _, err := f.WriteString(renderSummary(r, commit)); err != nil {
			return err
		}
	}

	resourceGaps, propertyGaps := splitGaps(r.Gaps)
	fmt.Printf("Octopus Server %s: %d missing resources, %d missing properties, %d unmapped resources, %d mapping problems, %d stale ignores\n",
		r.ServerVersion, len(resourceGaps), len(propertyGaps), len(r.UnmappedResources), len(r.MappingProblems), len(r.StaleIgnores))
	return nil
}

// readSwagger reads a file, or fetches a URL using OCTOPUS_APIKEY when it is set.
func readSwagger(location string) ([]byte, error) {
	if !strings.HasPrefix(location, "http://") && !strings.HasPrefix(location, "https://") {
		return os.ReadFile(location)
	}
	req, err := http.NewRequest(http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	if key := os.Getenv("OCTOPUS_APIKEY"); key != "" {
		req.Header.Set("X-Octopus-ApiKey", key)
	}
	resp, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s", location, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
