package octopusdeploy_framework

import (
	"testing"
)

func TestAccPlatformHubDockerContainerRegistryFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_docker_container_registry_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri                       = "https://index.docker.io"
  api_version                    = "v2"
  registry_path                  = "library"
  username                       = "user"
  password                       = "first-password"
  download_attempts              = 3
  download_retry_backoff_seconds = 7`,
			expect: map[string]string{
				"feed_uri": "https://index.docker.io", "api_version": "v2", "registry_path": "library", "username": "user",
				"password": "first-password", "download_attempts": "3", "download_retry_backoff_seconds": "7",
				"package_acquisition_location_options.#": "2",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri                       = "https://registry.example.com"
  api_version                    = "v1"
  registry_path                  = "other"
  username                       = "other-user"
  password                       = "second-password"
  download_attempts              = 1
  download_retry_backoff_seconds = 0`,
			expect: map[string]string{
				"feed_uri": "https://registry.example.com", "api_version": "v1", "registry_path": "other", "username": "other-user",
				"password": "second-password", "download_attempts": "1", "download_retry_backoff_seconds": "0",
			},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri = "https://registry.example.com"`,
			expect:  map[string]string{"download_attempts": "5", "download_retry_backoff_seconds": "10"},
			absent:  []string{"api_version", "registry_path", "username", "password"},
			secrets: map[string]bool{"Password": false},
		},
	)
}

func TestAccPlatformHubDockerContainerRegistryFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_docker_container_registry_feed", `  feed_uri = "https://index.docker.io"`)
}

func TestAccPlatformHubAzureContainerRegistryFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_azure_container_registry_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri                       = "https://example.azurecr.io"
  api_version                    = "v2"
  registry_path                  = "team"
  username                       = "user"
  password                       = "first-password"
  download_attempts              = 3
  download_retry_backoff_seconds = 7`,
			expect: map[string]string{
				"feed_uri": "https://example.azurecr.io", "api_version": "v2", "registry_path": "team", "username": "user",
				"password": "first-password", "download_attempts": "3", "download_retry_backoff_seconds": "7",
			},
			absent:  []string{"oidc_authentication"},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			// Switch from a username and password to OIDC.
			config: `
  feed_uri = "https://other.azurecr.io"
  oidc_authentication = {
    client_id    = "00000000-0000-0000-0000-000000000001"
    tenant_id    = "00000000-0000-0000-0000-000000000002"
    audience     = "api://AzureADTokenExchange"
    subject_keys = ["space", "feed"]
  }`,
			expect: map[string]string{
				"feed_uri":                           "https://other.azurecr.io",
				"oidc_authentication.client_id":      "00000000-0000-0000-0000-000000000001",
				"oidc_authentication.tenant_id":      "00000000-0000-0000-0000-000000000002",
				"oidc_authentication.audience":       "api://AzureADTokenExchange",
				"oidc_authentication.subject_keys.#": "2",
				"oidc_authentication.subject_keys.0": "space",
				"download_attempts":                  "5",
				"download_retry_backoff_seconds":     "10",
			},
			absent:  []string{"api_version", "registry_path", "username", "password"},
			secrets: map[string]bool{"Password": false},
		},
		platformHubFeedStep{
			config: `
  feed_uri = "https://other.azurecr.io"
  username = "user"
  password = "second-password"`,
			expect:  map[string]string{"username": "user", "password": "second-password"},
			absent:  []string{"oidc_authentication"},
			secrets: map[string]bool{"Password": true},
		},
	)
}

func TestAccPlatformHubAzureContainerRegistryFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_azure_container_registry_feed", `  feed_uri = "https://example.azurecr.io"`)
}

func TestAccPlatformHubGoogleContainerRegistryFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_google_container_registry_feed", []string{"password"},
		platformHubFeedStep{
			config: `
  feed_uri = "https://gcr.io"
  oidc_authentication = {
    audience     = "audience"
    subject_keys = ["space", "feed"]
  }`,
			expect: map[string]string{
				"feed_uri":                           "https://gcr.io",
				"oidc_authentication.audience":       "audience",
				"oidc_authentication.subject_keys.#": "2",
			},
			absent:  []string{"username", "password"},
			secrets: map[string]bool{"Password": false},
		},
		platformHubFeedStep{
			// Switch from OIDC to a service account key.
			config: `
  feed_uri                       = "https://us.gcr.io"
  api_version                    = "v2"
  registry_path                  = "project"
  username                       = "_json_key"
  password                       = "{\"type\":\"service_account\"}"
  download_attempts              = 2
  download_retry_backoff_seconds = 3`,
			expect: map[string]string{
				"feed_uri": "https://us.gcr.io", "api_version": "v2", "registry_path": "project", "username": "_json_key",
				"download_attempts": "2", "download_retry_backoff_seconds": "3",
			},
			absent:  []string{"oidc_authentication"},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri = "https://us.gcr.io"
  username = "_json_key"
  password = "{\"type\":\"other\"}"`,
			expect:  map[string]string{"password": `{"type":"other"}`, "download_attempts": "5", "download_retry_backoff_seconds": "10"},
			absent:  []string{"api_version", "registry_path", "oidc_authentication"},
			secrets: map[string]bool{"Password": true},
		},
		platformHubFeedStep{
			config: `
  feed_uri = "https://us.gcr.io"`,
			absent:  []string{"username", "password"},
			secrets: map[string]bool{"Password": false},
		},
	)
}

func TestAccPlatformHubGoogleContainerRegistryFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_google_container_registry_feed", `  feed_uri = "https://gcr.io"`)
}

func TestAccPlatformHubAwsElasticContainerRegistryFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_aws_elastic_container_registry_feed", []string{"secret_key"},
		platformHubFeedStep{
			config: `
  region     = "us-east-1"
  access_key = "first-access-key"
  secret_key = "first-secret-key"`,
			expect: map[string]string{
				"region": "us-east-1", "access_key": "first-access-key", "secret_key": "first-secret-key",
				"package_acquisition_location_options.#": "2",
			},
			absent:  []string{"oidc_authentication"},
			secrets: map[string]bool{"SecretKey": true},
		},
		platformHubFeedStep{
			config: `
  region     = "us-west-2"
  access_key = "second-access-key"
  secret_key = "second-secret-key"`,
			expect:  map[string]string{"region": "us-west-2", "access_key": "second-access-key", "secret_key": "second-secret-key"},
			secrets: map[string]bool{"SecretKey": true},
		},
		platformHubFeedStep{
			// Switch from keys to OIDC.
			config: `
  region = "us-west-2"
  oidc_authentication = {
    role_arn         = "arn:aws:iam::123456789012:role/ecr"
    session_duration = "3600"
    audience         = "sts.amazonaws.com"
    subject_keys     = ["space"]
  }`,
			expect: map[string]string{
				"oidc_authentication.role_arn":         "arn:aws:iam::123456789012:role/ecr",
				"oidc_authentication.session_duration": "3600",
				"oidc_authentication.audience":         "sts.amazonaws.com",
				"oidc_authentication.subject_keys.#":   "1",
			},
			absent:  []string{"access_key", "secret_key"},
			secrets: map[string]bool{"SecretKey": false},
		},
	)
}

func TestAccPlatformHubAwsElasticContainerRegistryFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_aws_elastic_container_registry_feed", `
  region     = "us-east-1"
  access_key = "access-key"
  secret_key = "secret-key"`)
}
