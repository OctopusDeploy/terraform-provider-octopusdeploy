package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Feeds the data source's attributes into terraform_data, which plans a change if any of them differ after upgrading.
// The id holds a timestamp that changes on every read, so it is left out.
func TestTeamsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := fmt.Sprintf(`
resource "octopusdeploy_team" "team" {
  name        = "%[1]s"
  description = "Team %[1]s"
  space_id    = "%[2]s"

  external_security_group {
    id                  = "S-1-5-21-%[1]s"
    display_name        = "Group %[1]s"
    display_id_and_name = true
  }
}

resource "octopusdeploy_team" "bare" {
  name = "%[1]s bare"
}

data "octopusdeploy_teams" "teams" {
  ids            = [octopusdeploy_team.team.id, octopusdeploy_team.bare.id]
  include_system = true
  partial_name   = "%[1]s"
  skip           = 0
  spaces         = ["%[2]s"]
  take           = 10
}

# System teams such as Everyone have users and no space.
data "octopusdeploy_teams" "system" {
  include_system = true
  partial_name   = "Everyone"
}

resource "terraform_data" "teams" {
  input = {
    ids            = data.octopusdeploy_teams.teams.ids
    include_system = data.octopusdeploy_teams.teams.include_system
    partial_name   = data.octopusdeploy_teams.teams.partial_name
    skip           = data.octopusdeploy_teams.teams.skip
    spaces         = data.octopusdeploy_teams.teams.spaces
    take           = data.octopusdeploy_teams.teams.take
    teams          = data.octopusdeploy_teams.teams.teams
    system         = data.octopusdeploy_teams.system.teams
  }
}`, name, space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testTeamDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_teams.teams", "teams.#", "2"),
					resource.TestCheckResourceAttrSet("data.octopusdeploy_teams.system", "teams.0.users.#"),
				),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_teams.teams", "teams.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("data.octopusdeploy_teams.teams", "teams.*", map[string]string{"external_security_group.0.display_id_and_name": "true"}),
				),
			},
		},
	})
}
