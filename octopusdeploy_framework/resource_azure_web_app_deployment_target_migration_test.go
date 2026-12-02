package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// deploymentTargetMigrationAzureAccount returns an Azure service principal account for the Azure target tests.
func deploymentTargetMigrationAzureAccount(name string) string {
	return fmt.Sprintf(`
		resource "octopusdeploy_azure_service_principal" "target" {
			name            = "azure %[1]s"
			application_id  = "00000000-1111-2222-3333-444444444444"
			password        = "test-client-secret"
			subscription_id = "00000000-1111-2222-3333-444444444444"
			tenant_id       = "00000000-1111-2222-3333-444444444444"
		}
	`, name)
}

func testAzureWebAppDeploymentTargetMigration(t *testing.T, attributes string) {
	dependencies := func(name string) string {
		return deploymentTargetMigrationDependencies(name) + deploymentTargetMigrationAzureAccount(name)
	}
	testDeploymentTargetMigration(t, "octopusdeploy_azure_web_app_deployment_target", dependencies, `
			account_id          = octopusdeploy_azure_service_principal.target.id
			resource_group_name = "resource-group"
			web_app_name        = "web-app"
	`+attributes)
}

func TestAzureWebAppDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureWebAppDeploymentTargetMigration(t, `
			web_app_slot_name = "staging"
	`+deploymentTargetMigrationSharedAttributes)
}

func TestAzureWebAppDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureWebAppDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestAzureWebAppDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureWebAppDeploymentTargetMigration(t, `
			web_app_slot_name = ""
	`+deploymentTargetMigrationZeroAttributes)
}

func TestAzureWebAppDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_azure_web_app_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_azure_web_app_deployment_targets.missing.azure_web_app_deployment_targets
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
