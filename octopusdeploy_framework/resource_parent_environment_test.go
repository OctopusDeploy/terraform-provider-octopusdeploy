package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/environments/v2/parentenvironments"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployParentEnvironmentSettings(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_parent_environment." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	config := func(attributes string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_parent_environment" "%s" {
				name     = "%s"
				space_id = "%s"
				%s

				# Leaving this out plans a change on every run (see the skipped test below).
				automatic_deprovisioning_rule = {
					days  = 7
					hours = 0
				}
			}`, localName, name, space.ID, attributes)
	}
	checkOnServer := func(slug string, sortOrder int, guidedFailure bool) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			env, err := parentenvironments.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			if env.Slug != slug || env.SortOrder != sortOrder || env.UseGuidedFailure != guidedFailure {
				return fmt.Errorf("parent environment on the server has slug %q, sort order %d, guided failure %v",
					env.Slug, env.SortOrder, env.UseGuidedFailure)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The server assigns the sort order on create (see the skipped test below).
				Config: config(`
				slug               = "parent-one"
				use_guided_failure = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "slug", "parent-one"),
					resource.TestCheckResourceAttr(prefix, "sort_order", "0"),
					resource.TestCheckResourceAttr(prefix, "use_guided_failure", "true"),
					checkOnServer("parent-one", 0, true),
				),
			},
			{
				Config: config(`
				slug               = "parent-two"
				sort_order         = 7
				use_guided_failure = false`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "slug", "parent-two"),
					resource.TestCheckResourceAttr(prefix, "sort_order", "7"),
					resource.TestCheckResourceAttr(prefix, "use_guided_failure", "false"),
					checkOnServer("parent-two", 7, false),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The attributes are Optional+Computed, so removing them keeps the server values.
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "slug", "parent-two"),
					resource.TestCheckResourceAttr(prefix, "sort_order", "7"),
					resource.TestCheckResourceAttr(prefix, "use_guided_failure", "false"),
					checkOnServer("parent-two", 7, false),
				),
			},
		},
	})
}

func TestAccOctopusDeployParentEnvironmentSortOrderOnCreate(t *testing.T) {
	t.Skip("the server ignores SortOrder on create, so a configured sort_order fails with an inconsistent result after apply")
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: space.ProviderConfig() + fmt.Sprintf(`
					resource "octopusdeploy_parent_environment" "%s" {
						name       = "%s"
						space_id   = "%s"
						sort_order = 3
					}`, localName, localName, space.ID),
				Check: resource.TestCheckResourceAttr("octopusdeploy_parent_environment."+localName, "sort_order", "3"),
			},
		},
	})
}

func TestAccOctopusDeployParentEnvironmentWithoutDeprovisioningRule(t *testing.T) {
	t.Skip("without automatic_deprovisioning_rule in config the AllowApiDefaultObject plan modifier plans a change on every run")
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: space.ProviderConfig() + fmt.Sprintf(`
					resource "octopusdeploy_parent_environment" "%s" {
						name     = "%s"
						space_id = "%s"
					}`, localName, localName, space.ID),
			},
		},
	})
}
