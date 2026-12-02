package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func azureCloudServiceTargetMigrationDependencies(name string) string {
	return deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_subscription_account" "target" {
			name            = "azure subscription %s"
			subscription_id = "00000000-1111-2222-3333-444444444444"
		}`, name)
}

const azureCloudServiceTargetMigrationRequiredAttributes = `
			account_id           = octopusdeploy_azure_subscription_account.target.id
			cloud_service_name   = "cloud-service"
			storage_account_name = "storage-account"
`

func testAzureCloudServiceDeploymentTargetMigration(t *testing.T, attributes string) {
	t.Skip(azureCloudServiceUnsupported)
	testDeploymentTargetMigration(t, "octopusdeploy_azure_cloud_service_deployment_target", azureCloudServiceTargetMigrationDependencies, azureCloudServiceTargetMigrationRequiredAttributes+attributes)
}

func TestAzureCloudServiceDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureCloudServiceDeploymentTargetMigration(t, `
			default_worker_pool_id     = "WorkerPools-1"
			slot                       = "Staging"
			swap_if_possible           = true
			use_current_instance_count = true
	`+deploymentTargetMigrationSharedAttributes)
}

func TestAzureCloudServiceDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureCloudServiceDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestAzureCloudServiceDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureCloudServiceDeploymentTargetMigration(t, `
			default_worker_pool_id     = ""
			slot                       = ""
			swap_if_possible           = false
			use_current_instance_count = false
	`+deploymentTargetMigrationZeroAttributes)
}

func TestAzureCloudServiceDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_azure_cloud_service_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_azure_cloud_service_deployment_targets.missing.azure_cloud_service_deployment_targets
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
