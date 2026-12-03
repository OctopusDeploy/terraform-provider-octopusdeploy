package octopusdeploy_framework

import (
	"fmt"
	"testing"
)

// The GitHub repository, Maven, npm and PyPI feeds have the same attributes.
var platformHubPackageFeeds = map[string]string{
	"octopusdeploy_platform_hub_github_repository_feed": "https://api.github.com",
	"octopusdeploy_platform_hub_maven_feed":             "https://repo.maven.apache.org/maven2/",
	"octopusdeploy_platform_hub_npm_feed":               "https://registry.npmjs.org",
	"octopusdeploy_platform_hub_pypi_feed":              "https://pypi.org",
}

func TestAccPlatformHubPackageFeeds(t *testing.T) {
	for resourceType, feedURI := range platformHubPackageFeeds {
		t.Run(resourceType, func(t *testing.T) {
			testPlatformHubFeedLifecycle(t, resourceType, []string{"password"},
				platformHubFeedStep{
					config: fmt.Sprintf(`
  feed_uri                       = %q
  username                       = "user"
  password                       = "first-password"
  download_attempts              = 3
  download_retry_backoff_seconds = 7`, feedURI),
					expect: map[string]string{
						"feed_uri": feedURI, "username": "user", "password": "first-password",
						"download_attempts": "3", "download_retry_backoff_seconds": "7",
						"package_acquisition_location_options.#": "2",
					},
					secrets: map[string]bool{"Password": true},
				},
				platformHubFeedStep{
					config: `
  feed_uri                       = "https://packages.example.com"
  username                       = "other-user"
  password                       = "second-password"
  download_attempts              = 1
  download_retry_backoff_seconds = 0`,
					expect: map[string]string{
						"feed_uri": "https://packages.example.com", "username": "other-user", "password": "second-password",
						"download_attempts": "1", "download_retry_backoff_seconds": "0",
					},
					secrets: map[string]bool{"Password": true},
				},
				platformHubFeedStep{
					config:  `  feed_uri = "https://packages.example.com"`,
					expect:  map[string]string{"download_attempts": "5", "download_retry_backoff_seconds": "10"},
					absent:  []string{"username", "password"},
					secrets: map[string]bool{"Password": false},
				},
			)
		})
	}
}

func TestAccPlatformHubPackageFeedsDeletedOutsideTerraform(t *testing.T) {
	for resourceType, feedURI := range platformHubPackageFeeds {
		t.Run(resourceType, func(t *testing.T) {
			testPlatformHubFeedDeletedOutsideTerraform(t, resourceType, fmt.Sprintf("  feed_uri = %q", feedURI))
		})
	}
}

func TestAccPlatformHubNuGetFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_nuget_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri                       = "https://api.nuget.org/v3/index.json"
  is_enhanced_mode               = false
  username                       = "user"
  password                       = "first-password"
  download_attempts              = 3
  download_retry_backoff_seconds = 7`,
			expect: map[string]string{
				"feed_uri": "https://api.nuget.org/v3/index.json", "is_enhanced_mode": "false", "username": "user",
				"password": "first-password", "download_attempts": "3", "download_retry_backoff_seconds": "7",
				"package_acquisition_location_options.#": "2",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri         = "https://nuget.example.com/v3/index.json"
  is_enhanced_mode = true
  username         = "other-user"
  password         = "second-password"`,
			expect: map[string]string{
				"feed_uri": "https://nuget.example.com/v3/index.json", "is_enhanced_mode": "true", "username": "other-user",
				"password": "second-password", "download_attempts": "5", "download_retry_backoff_seconds": "10",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config:  `  feed_uri = "https://nuget.example.com/v3/index.json"`,
			expect:  map[string]string{"is_enhanced_mode": "true"},
			absent:  []string{"username", "password"},
			secrets: map[string]bool{"Password": false},
		},
	)
}

func TestAccPlatformHubNuGetFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_nuget_feed", `  feed_uri = "https://api.nuget.org/v3/index.json"`)
}

func TestAccPlatformHubHelmFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_helm_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri = "https://charts.example.com"
  username = "user"
  password = "first-password"`,
			expect: map[string]string{
				"feed_uri": "https://charts.example.com", "username": "user", "password": "first-password",
				"package_acquisition_location_options.#": "3",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri = "https://other-charts.example.com"
  username = "other-user"
  password = "second-password"`,
			expect:  map[string]string{"feed_uri": "https://other-charts.example.com", "username": "other-user", "password": "second-password"},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config:  `  feed_uri = "https://other-charts.example.com"`,
			absent:  []string{"username", "password"},
			secrets: map[string]bool{"Password": false},
		},
	)
}

func TestAccPlatformHubHelmFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_helm_feed", `  feed_uri = "https://charts.example.com"`)
}

func TestAccPlatformHubOciRegistryFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_oci_registry_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri = "oci://registry-1.docker.io"
  username = "user"
  password = "first-password"`,
			expect:  map[string]string{"feed_uri": "oci://registry-1.docker.io", "username": "user", "password": "first-password"},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri = "oci://registry.example.com"
  username = "other-user"
  password = "second-password"`,
			expect:  map[string]string{"feed_uri": "oci://registry.example.com", "username": "other-user", "password": "second-password"},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config:  `  feed_uri = "oci://registry.example.com"`,
			absent:  []string{"username", "password"},
			secrets: map[string]bool{"Password": false},
		},
	)
}

func TestAccPlatformHubOciRegistryFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_oci_registry_feed", `  feed_uri = "oci://registry-1.docker.io"`)
}

func TestAccPlatformHubArtifactoryGenericFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_artifactory_generic_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri     = "https://example.jfrog.io"
  repository   = "generic-local"
  layout_regex = "(?<id>[^/]+)/(?<version>[^/]+)"
  username     = "user"
  password     = "first-password"`,
			expect: map[string]string{
				"feed_uri": "https://example.jfrog.io", "repository": "generic-local", "layout_regex": "(?<id>[^/]+)/(?<version>[^/]+)",
				"username": "user", "password": "first-password", "package_acquisition_location_options.#": "2",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri     = "https://other.jfrog.io"
  repository   = "generic-remote"
  layout_regex = "x.*"
  username     = "other-user"
  password     = "second-password"`,
			expect: map[string]string{
				"feed_uri": "https://other.jfrog.io", "repository": "generic-remote", "layout_regex": "x.*",
				"username": "other-user", "password": "second-password",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri   = "https://other.jfrog.io"
  repository = "generic-remote"`,
			absent:  []string{"layout_regex", "username", "password"},
			secrets: map[string]bool{"Password": false},
		},
	)
}

func TestAccPlatformHubArtifactoryGenericFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_artifactory_generic_feed", `
  feed_uri   = "https://example.jfrog.io"
  repository = "generic-local"`)
}
