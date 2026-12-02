package octopusdeploy_framework

import (
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// accountMigrationScopeConfig declares the environments, tenant and tenant tag that the account migration tests
// scope their accounts to: octopusdeploy_environment.env1/env2, octopusdeploy_tenant.tenant and the tenant tag
// "<tag set name>/tag".
func accountMigrationScopeConfig(spaceID string, prefix string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_environment" "env1" {
  name     = "%[1]s-env1"
  space_id = "%[2]s"
}

resource "octopusdeploy_environment" "env2" {
  name     = "%[1]s-env2"
  space_id = "%[2]s"
}

resource "octopusdeploy_tenant" "tenant" {
  name     = "%[1]s-tenant"
  space_id = "%[2]s"
}

resource "octopusdeploy_tag_set" "tag_set" {
  name       = "%[1]s-tags"
  space_id   = "%[2]s"
  sort_order = 1
}

resource "octopusdeploy_tag" "tag" {
  name       = "tag"
  color      = "#333333"
  sort_order = 1
  tag_set_id = octopusdeploy_tag_set.tag_set.id
}
`, prefix, spaceID)
}

// testAccountsDestroyed checks that no account of the given resource type is left in its space.
func testAccountsDestroyed(resourceType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}

			if account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil && account != nil {
				return fmt.Errorf("account (%s) still exists", rs.Primary.ID)
			}
		}

		return nil
	}
}
