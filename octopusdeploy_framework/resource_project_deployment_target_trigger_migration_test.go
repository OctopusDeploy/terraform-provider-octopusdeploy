package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestProjectDeploymentTargetTriggerResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := projectDeploymentTargetTriggerMigrationConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: projectDeploymentTargetTriggerMigrationCheckDestroy(space),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestProjectDeploymentTargetTriggerResource_UpgradeFromSDK_Defaults(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := projectDeploymentTargetTriggerMigrationDefaultsConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: projectDeploymentTargetTriggerMigrationCheckDestroy(space),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func projectDeploymentTargetTriggerMigrationDependencies(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_lifecycle" "lifecycle" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_project_group" "group" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_environment" "environment" {
  space_id   = "%[1]s"
  name       = "%[2]s"
  sort_order = 1 # 0 on create makes the server assign its own sort order
}

resource "octopusdeploy_project" "project" {
  space_id         = "%[1]s"
  name             = "%[2]s"
  lifecycle_id     = octopusdeploy_lifecycle.lifecycle.id
  project_group_id = octopusdeploy_project_group.group.id
}
`, spaceID, name)
}

func projectDeploymentTargetTriggerMigrationConfig(spaceID, name string) string {
	return projectDeploymentTargetTriggerMigrationDependencies(spaceID, name) + fmt.Sprintf(`
resource "octopusdeploy_project_deployment_target_trigger" "trigger" {
  name             = "%s"
  project_id       = octopusdeploy_project.project.id
  should_redeploy  = true
  event_groups     = ["Machine", "MachineHealthChanged"]
  event_categories = ["MachineAdded", "MachineHealthy"]
  roles            = ["web-server", "app-server"]
  environment_ids  = [octopusdeploy_environment.environment.id]
}
`, name)
}

// Only the required attributes, so the SDK defaults and unset lists are migrated too.
func projectDeploymentTargetTriggerMigrationDefaultsConfig(spaceID, name string) string {
	return projectDeploymentTargetTriggerMigrationDependencies(spaceID, name) + fmt.Sprintf(`
resource "octopusdeploy_project_deployment_target_trigger" "trigger" {
  name         = "%s"
  project_id   = octopusdeploy_project.project.id
  event_groups = ["Machine"]
}
`, name)
}

func projectDeploymentTargetTriggerMigrationCheckDestroy(space *TestSpace) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "octopusdeploy_project_deployment_target_trigger" {
				continue
			}

			if trigger, err := triggers.GetById(octoClient, space.ID, rs.Primary.ID); err == nil && trigger != nil {
				return fmt.Errorf("project deployment target trigger (%s) still exists", rs.Primary.ID)
			}
		}

		return nil
	}
}
