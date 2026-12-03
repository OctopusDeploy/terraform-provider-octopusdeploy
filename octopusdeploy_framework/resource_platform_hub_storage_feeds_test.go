package octopusdeploy_framework

import (
	"testing"
)

func TestAccPlatformHubS3Feed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_s3_feed", []string{"secret_key"},
		platformHubFeedStep{
			config: `
  use_machine_credentials = false
  access_key              = "first-access-key"
  secret_key              = "first-secret-key"`,
			expect:  map[string]string{"use_machine_credentials": "false", "access_key": "first-access-key", "secret_key": "first-secret-key"},
			secrets: map[string]bool{"SecretKey": true},
		},
		platformHubFeedStep{
			config: `
  use_machine_credentials = false
  access_key              = "second-access-key"
  secret_key              = "second-secret-key"`,
			expect:  map[string]string{"access_key": "second-access-key", "secret_key": "second-secret-key"},
			secrets: map[string]bool{"SecretKey": true},
		},
		platformHubFeedStep{
			config:  `  use_machine_credentials = true`,
			expect:  map[string]string{"use_machine_credentials": "true"},
			absent:  []string{"access_key", "secret_key"},
			secrets: map[string]bool{"SecretKey": false},
		},
	)
}

func TestAccPlatformHubS3FeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_s3_feed", `  use_machine_credentials = true`)
}

func TestAccPlatformHubGcsStorageFeed(t *testing.T) {
	testPlatformHubFeedLifecycle(t, "octopusdeploy_platform_hub_gcs_storage_feed", []string{"service_account_json_key"},
		platformHubFeedStep{
			config: `
  use_service_account_key        = true
  service_account_json_key       = "{\"type\":\"service_account\"}"
  project                        = "first-project"
  download_attempts              = 3
  download_retry_backoff_seconds = 7`,
			expect: map[string]string{
				"use_service_account_key": "true", "service_account_json_key": `{"type":"service_account"}`, "project": "first-project",
				"download_attempts": "3", "download_retry_backoff_seconds": "7",
			},
			absent:  []string{"oidc_authentication"},
			secrets: map[string]bool{"ServiceAccountJsonKey": true},
		},
		platformHubFeedStep{
			config: `
  use_service_account_key  = true
  service_account_json_key = "{\"type\":\"other\"}"
  project                  = "second-project"`,
			expect: map[string]string{
				"service_account_json_key": `{"type":"other"}`, "project": "second-project",
				"download_attempts": "5", "download_retry_backoff_seconds": "10",
			},
			secrets: map[string]bool{"ServiceAccountJsonKey": true},
		},
		platformHubFeedStep{
			// Switch from a service account key to OIDC.
			config: `
  oidc_authentication = {
    audience     = "audience"
    subject_keys = ["space", "feed"]
  }`,
			expect: map[string]string{
				"use_service_account_key":            "false",
				"oidc_authentication.audience":       "audience",
				"oidc_authentication.subject_keys.#": "2",
			},
			absent:  []string{"service_account_json_key", "project"},
			secrets: map[string]bool{"ServiceAccountJsonKey": false},
		},
	)
}

func TestAccPlatformHubGcsStorageFeedDeletedOutsideTerraform(t *testing.T) {
	testPlatformHubFeedDeletedOutsideTerraform(t, "octopusdeploy_platform_hub_gcs_storage_feed", `
  oidc_authentication = {
    audience = "audience"
  }`)
}
