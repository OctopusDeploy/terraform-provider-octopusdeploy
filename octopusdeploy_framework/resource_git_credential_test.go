package octopusdeploy_framework

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"testing"
)

func TestGitCredentialBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_git_credential." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLifecycleExists(resourceName),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "description", description),
					resource.TestCheckResourceAttrSet(resourceName, "space_id"),
					resource.TestCheckResourceAttr(resourceName, "repository_restrictions.enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "repository_restrictions.allowed_repositories.#", "0"),
				),
				Config: testGitCredential(localName, name, description),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The API never returns the password.
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				Config: testGitCredentialWithRestrictions(localName, name, description),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "repository_restrictions.enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "repository_restrictions.allowed_repositories.#", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func testGitCredential(localName string, name string, description string) string {
	return fmt.Sprintf(`resource "octopusdeploy_git_credential" "%s" {
		name = "%s"
		  description  = "%s"
		  username     = "git_user"
		  password     = "secret_password"
          repository_restrictions = {
		    enabled = false
			allowed_repositories = []
          }
	}`, localName, name, description)
}

func testGitCredentialWithRestrictions(localName string, name string, description string) string {
	return fmt.Sprintf(`resource "octopusdeploy_git_credential" "%s" {
		name        = "%s"
		description = "%s"
		username    = "git_user"
		password    = "secret_password"
		repository_restrictions = {
			enabled              = true
			allowed_repositories = ["https://example.com/a.git", "https://example.com/b.git"]
		}
	}`, localName, name, description)
}
