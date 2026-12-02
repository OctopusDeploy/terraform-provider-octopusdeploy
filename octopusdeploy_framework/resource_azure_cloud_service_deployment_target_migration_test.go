package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAzureCloudServiceDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_subscription_account" "target" {
			name            = "azure subscription %[1]s"
			subscription_id = "00000000-1111-2222-3333-444444444444"
		}

		resource "octopusdeploy_azure_cloud_service_deployment_target" "target" {
			name                       = "cloud service %[1]s"
			account_id                 = octopusdeploy_azure_subscription_account.target.id
			cloud_service_name         = "cloud-service"
			storage_account_name       = "storage-account"
			default_worker_pool_id     = "WorkerPools-1"
			slot                       = "Staging"
			swap_if_possible           = true
			use_current_instance_count = true
			%[2]s
		}`, name, deploymentTargetMigrationSharedAttributes)

	testAzureCloudServiceDeploymentTargetMigration(t, config)
}

func TestAzureCloudServiceDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_subscription_account" "target" {
			name            = "azure subscription %[1]s"
			subscription_id = "00000000-1111-2222-3333-444444444444"
		}

		resource "octopusdeploy_azure_cloud_service_deployment_target" "target" {
			name                 = "cloud service %[1]s"
			environments         = [octopusdeploy_environment.target.id]
			roles                = ["migration-role"]
			account_id           = octopusdeploy_azure_subscription_account.target.id
			cloud_service_name   = "cloud-service"
			storage_account_name = "storage-account"
		}`, name)

	testAzureCloudServiceDeploymentTargetMigration(t, config)
}

func testAzureCloudServiceDeploymentTargetMigration(t *testing.T, config string) {
	t.Skip(azureCloudServiceUnsupported)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_azure_cloud_service_deployment_target"),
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
