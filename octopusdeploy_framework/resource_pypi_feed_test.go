package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployPyPiFeed(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_pypi_feed." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	updatedName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPyPiFeedCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testPyPiFeed(localName, name, "https://pypi.org/simple", 3),
				Check: resource.ComposeTestCheckFunc(
					testPyPiFeedExists(prefix),
					testFeedUsernameOnServer(prefix, "username"),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "feed_uri", "https://pypi.org/simple"),
					resource.TestCheckResourceAttr(prefix, "download_attempts", "3"),
				),
			},
			{
				Config: testPyPiFeed(localName, updatedName, "https://test.pypi.org/simple", 5),
				Check: resource.ComposeTestCheckFunc(
					testPyPiFeedExists(prefix),
					testFeedUsernameOnServer(prefix, "username"),
					resource.TestCheckResourceAttr(prefix, "name", updatedName),
					resource.TestCheckResourceAttr(prefix, "feed_uri", "https://test.pypi.org/simple"),
					resource.TestCheckResourceAttr(prefix, "download_attempts", "5"),
				),
			},
			{
				ResourceName:            prefix,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func testPyPiFeed(localName, name, feedURI string, downloadAttempts int) string {
	return fmt.Sprintf(`resource "octopusdeploy_pypi_feed" "%s" {
		name              = "%s"
		feed_uri          = "%s"
		download_attempts = %d
		username          = "username"
		password          = "password"
	}`, localName, name, feedURI, downloadAttempts)
}

func testPyPiFeedExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		feedID := s.RootModule().Resources[prefix].Primary.ID
		if _, err := feeds.GetByID(octoClient, octoClient.GetSpaceID(), feedID); err != nil {
			return err
		}
		return nil
	}
}

func testPyPiFeedCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_pypi_feed" {
			continue
		}
		if feed, err := feeds.GetByID(octoClient, octoClient.GetSpaceID(), rs.Primary.ID); err == nil && feed != nil {
			return fmt.Errorf("PyPI feed (%s) still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testFeedUsernameOnServer checks the username was stored on the server, not just kept in state.
func testFeedUsernameOnServer(prefix, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		feed, err := feeds.GetByID(octoClient, octoClient.GetSpaceID(), s.RootModule().Resources[prefix].Primary.ID)
		if err != nil {
			return err
		}
		if feed.GetUsername() != expected {
			return fmt.Errorf("username on the server = %q, want %q", feed.GetUsername(), expected)
		}
		return nil
	}
}
