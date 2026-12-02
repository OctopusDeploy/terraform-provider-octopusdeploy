package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestUserRoleResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	// supported_restrictions is left out: the server never stores it, so even 1.22.1 plans a change for it.
	config := func(name string) string {
		return fmt.Sprintf(`
resource "octopusdeploy_user_role" "role" {
  name                       = "%[1]s"
  description                = "User role %[1]s"
  can_be_deleted             = true
  granted_space_permissions  = ["AccountCreate", "AccountView"]
  granted_system_permissions = ["SpaceView", "TeamView"]
}`, name)
	}

	testUserRoleMigration(t, config)
}

// The SDK stored "" for the unconfigured description, and empty lists for the permissions once it had refreshed them;
// upgrading must not plan to change them.
func TestUserRoleResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	config := func(name string) string {
		return fmt.Sprintf(`
resource "octopusdeploy_user_role" "role" {
  name = "%s"
}`, name)
	}

	testUserRoleMigration(t, config)
}

func TestUserRoleResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	useRegistryProviders(t)

	config := func(name string) string {
		return fmt.Sprintf(`
resource "octopusdeploy_user_role" "role" {
  name                       = "%s"
  description                = ""
  granted_space_permissions  = []
  granted_system_permissions = []
  supported_restrictions     = []
}`, name)
	}

	testUserRoleMigration(t, config)
}

func testUserRoleMigration(t *testing.T, config func(name string) string) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccUserRoleCheckDestroy,
		Steps:        upgradeAndRollbackSteps(t, config(name), config(name+"renamed")),
	})
}

// Feeds the data source's attributes into terraform_data, which plans a change if any of them differ after upgrading.
// The id holds a timestamp that changes on every read, so it is left out.
func TestUserRolesDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := fmt.Sprintf(`
resource "octopusdeploy_user_role" "role" {
  name                       = "%[1]s"
  description                = "User role %[1]s"
  granted_space_permissions  = ["AccountCreate", "AccountView"]
  granted_system_permissions = ["SpaceView"]
}

resource "octopusdeploy_user_role" "bare" {
  name = "%[1]s bare"
}

data "octopusdeploy_user_roles" "roles" {
  ids          = [octopusdeploy_user_role.role.id, octopusdeploy_user_role.bare.id]
  partial_name = "%[1]s"
  skip         = 0
  take         = 10
  space_id     = "%[2]s"
}

resource "terraform_data" "user_roles" {
  input = {
    ids          = data.octopusdeploy_user_roles.roles.ids
    partial_name = data.octopusdeploy_user_roles.roles.partial_name
    skip         = data.octopusdeploy_user_roles.roles.skip
    take         = data.octopusdeploy_user_roles.roles.take
    space_id     = data.octopusdeploy_user_roles.roles.space_id
    user_roles   = data.octopusdeploy_user_roles.roles.user_roles
  }
}`, name, space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccUserRoleCheckDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check:             resource.TestCheckResourceAttr("data.octopusdeploy_user_roles.roles", "user_roles.#", "2"),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.TestCheckResourceAttr("data.octopusdeploy_user_roles.roles", "user_roles.#", "2"),
			},
		},
	})
}
