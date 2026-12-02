package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Unlike the target type data sources, 1.22.1 can read a found target here, so the test compares a real result.
func TestDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_cloud_region_deployment_target" "target" {
			name                   = "cloud region %[1]s"
			default_worker_pool_id = "WorkerPools-1"
			%[2]s
		}

		data "octopusdeploy_deployment_targets" "found" {
			communication_styles = ["None"]
			environments         = [octopusdeploy_environment.target.id]
			partial_name         = octopusdeploy_cloud_region_deployment_target.target.name
			roles                = ["migration-role-a"]
			is_disabled          = true
			skip                 = 0
			take                 = 10
			depends_on           = [octopusdeploy_cloud_region_deployment_target.target]
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_deployment_targets.found.deployment_targets
		}`, name, deploymentTargetMigrationSharedAttributes)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_cloud_region_deployment_target"),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check:             resource.TestCheckResourceAttr("data.octopusdeploy_deployment_targets.found", "deployment_targets.#", "1"),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
