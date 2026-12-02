package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployDockerContainerRegistry(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_docker_container_registry." + localName

	apiVersion := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	feedURI := "https://index.docker.io"
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	password := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	registryPath := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	username := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	checks := func(attempts, backoff int) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			testDockerContainerRegistryExists(prefix),
			resource.TestCheckResourceAttr(prefix, "api_version", apiVersion),
			resource.TestCheckResourceAttr(prefix, "feed_uri", feedURI),
			resource.TestCheckResourceAttr(prefix, "name", name),
			resource.TestCheckResourceAttr(prefix, "password", password),
			resource.TestCheckResourceAttr(prefix, "registry_path", registryPath),
			resource.TestCheckResourceAttr(prefix, "username", username),
			resource.TestCheckResourceAttr(prefix, "download_attempts", fmt.Sprint(attempts)),
			resource.TestCheckResourceAttr(prefix, "download_retry_backoff_seconds", fmt.Sprint(backoff)),
			testFeedDownloadSettingsOnServer(prefix, attempts, backoff),
		)
	}
	config := func(downloadSettings string) string {
		return testDockerContainerRegistryBasic(localName, apiVersion, feedURI, name, registryPath, username, password, downloadSettings)
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testDockerContainerRegistryCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check:  checks(3, 15),
				Config: config(testFeedDownloadSettings(3, 15)),
			},
			{
				Check:  checks(4, 20),
				Config: config(testFeedDownloadSettings(4, 20)),
			},
			{
				ResourceName:            prefix,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				// Removing the settings from config goes back to the schema defaults.
				Check:  checks(5, 10),
				Config: config(""),
			},
		},
	})
}

func testDockerContainerRegistryBasic(localName string, apiVersion string, feedURI string, name string, registryPath string, username string, password string, downloadSettings string) string {
	return fmt.Sprintf(`resource "octopusdeploy_docker_container_registry" "%s" {
		api_version = "%s"
		feed_uri = "%s"
		name = "%s"
		password = "%s"
		registry_path = "%s"
		username = "%s"
		%s
	}`, localName, apiVersion, feedURI, name, password, registryPath, username, downloadSettings)
}

// testFeedDownloadSettings returns the download retry attributes for a feed config.
func testFeedDownloadSettings(attempts, backoff int) string {
	return fmt.Sprintf(`
		download_attempts              = %d
		download_retry_backoff_seconds = %d`, attempts, backoff)
}

// testFeedDownloadSettingsOnServer checks the server stored the download retry settings.
func testFeedDownloadSettingsOnServer(prefix string, attempts, backoff int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		feed, err := feeds.GetByID(octoClient, octoClient.GetSpaceID(), s.RootModule().Resources[prefix].Primary.ID)
		if err != nil {
			return err
		}
		feedResource, err := feeds.ToFeedResource(feed)
		if err != nil {
			return err
		}
		if feedResource.DownloadAttempts != attempts || feedResource.DownloadRetryBackoffSeconds != backoff {
			return fmt.Errorf("download settings on the server = %d/%d, want %d/%d",
				feedResource.DownloadAttempts, feedResource.DownloadRetryBackoffSeconds, attempts, backoff)
		}
		return nil
	}
}

func testDockerContainerRegistryExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		feedID := s.RootModule().Resources[prefix].Primary.ID
		if _, err := octoClient.Feeds.GetByID(feedID); err != nil {
			return err
		}

		return nil
	}
}

func testDockerContainerRegistryCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_docker_container_registry" {
			continue
		}

		feed, err := octoClient.Feeds.GetByID(rs.Primary.ID)
		if err == nil && feed != nil {
			return fmt.Errorf("Docker Container Registry (%s) still exists", rs.Primary.ID)
		}
	}

	return nil
}
