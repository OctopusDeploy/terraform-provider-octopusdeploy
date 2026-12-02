package octopusdeploy_framework

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"strconv"
	"testing"
)

// The server decides package acquisition locations from the feed type and ignores what the client sends.
func TestAccOctopusDeployNuGetFeedPackageAcquisitionLocationOptions(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_nuget_feed." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(options string) string {
		return fmt.Sprintf(`
			resource "octopusdeploy_nuget_feed" "%s" {
				name                                 = "%s"
				feed_uri                             = "http://test.com"
				package_acquisition_location_options = %s
			}`, localName, name, options)
	}

	t.Run("server values", func(t *testing.T) {
		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { TestAccPreCheck(t) },
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			CheckDestroy:             testOctopusDeployNuGetFeedDestroy,
			Steps: []resource.TestStep{
				{
					Config: config(`["Server", "ExecutionTarget"]`),
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr(prefix, "package_acquisition_location_options.#", "2"),
						resource.TestCheckResourceAttr(prefix, "package_acquisition_location_options.0", "Server"),
						resource.TestCheckResourceAttr(prefix, "package_acquisition_location_options.1", "ExecutionTarget"),
					),
				},
			},
		})
	})

	t.Run("other values", func(t *testing.T) {
		t.Skip("the server ignores the value, so anything but its own list fails with an inconsistent result after apply")
		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { TestAccPreCheck(t) },
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			CheckDestroy:             testOctopusDeployNuGetFeedDestroy,
			Steps: []resource.TestStep{
				{
					Config: config(`["ExecutionTarget"]`),
					Check:  resource.TestCheckResourceAttr(prefix, "package_acquisition_location_options.#", "1"),
				},
			},
		})
	})
}

func TestAccOctopusDeployNuGetFeedBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_nuget_feed." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	feedURI := "http://test.com"
	isEnhancedMode := true
	username := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	password := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	updatedName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy:             testOctopusDeployNuGetFeedDestroy,
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testOctopusDeployNuGetFeedExists(prefix),
					resource.TestCheckResourceAttr(prefix, "feed_uri", feedURI),
					resource.TestCheckResourceAttr(prefix, "is_enhanced_mode", strconv.FormatBool(isEnhancedMode)),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "password", password),
					resource.TestCheckResourceAttr(prefix, "username", username),
				),
				Config: testAccNuGetFeed(localName, name, feedURI, username, password, isEnhancedMode),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testOctopusDeployNuGetFeedExists(prefix),
					resource.TestCheckResourceAttr(prefix, "feed_uri", feedURI),
					resource.TestCheckResourceAttr(prefix, "is_enhanced_mode", strconv.FormatBool(isEnhancedMode)),
					resource.TestCheckResourceAttr(prefix, "name", updatedName),
					resource.TestCheckResourceAttr(prefix, "password", password),
					resource.TestCheckResourceAttr(prefix, "username", username),
				),
				Config: testAccNuGetFeed(localName, updatedName, feedURI, username, password, isEnhancedMode),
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

func testAccNuGetFeed(localName string, name string, feedURI string, username string, password string, isEnhancedMode bool) string {
	return fmt.Sprintf(`resource "octopusdeploy_nuget_feed" "%s" {
		feed_uri         = "%s"
		is_enhanced_mode = %v
		name             = "%s"
		password         = "%s"
		username         = "%s"
	}`, localName, feedURI, isEnhancedMode, name, password, username)
}

func testOctopusDeployNuGetFeedExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		feedID := s.RootModule().Resources[prefix].Primary.ID
		if _, err := octoClient.Feeds.GetByID(feedID); err != nil {
			return err
		}

		return nil
	}
}

func testOctopusDeployNuGetFeedDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_nuget_feed" {
			continue
		}

		_, err := octoClient.Feeds.GetByID(rs.Primary.ID)
		if err == nil {
			return fmt.Errorf("feed (%s) still exists", rs.Primary.ID)
		}
	}

	return nil
}
