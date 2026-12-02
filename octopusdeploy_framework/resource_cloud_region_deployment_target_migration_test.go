package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func testCloudRegionDeploymentTargetMigration(t *testing.T, attributes string) {
	testDeploymentTargetMigration(t, "octopusdeploy_cloud_region_deployment_target", deploymentTargetMigrationDependencies, attributes)
}

func TestCloudRegionDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testCloudRegionDeploymentTargetMigration(t, `
			default_worker_pool_id = "WorkerPools-1"
	`+deploymentTargetMigrationSharedAttributes)
}

func TestCloudRegionDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testCloudRegionDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestCloudRegionDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testCloudRegionDeploymentTargetMigration(t, `
			default_worker_pool_id = ""
	`+deploymentTargetMigrationZeroAttributes)
}

func TestCloudRegionDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_cloud_region_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_cloud_region_deployment_targets.missing.cloud_region_deployment_targets
		}`, deploymentTargetsMissingFilters(acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)))

	resource.Test(t, resource.TestCase{
		PreCheck: func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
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
