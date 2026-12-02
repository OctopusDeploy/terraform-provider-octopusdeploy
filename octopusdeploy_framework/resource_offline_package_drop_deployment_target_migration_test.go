package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The server requires the encryption password.
func testOfflinePackageDropDeploymentTargetMigration(t *testing.T, attributes string) {
	testDeploymentTargetMigration(t, "octopusdeploy_offline_package_drop_deployment_target", deploymentTargetMigrationDependencies, `
			applications_directory                  = "C:\\Applications"
			working_directory                       = "C:\\Octopus"
			sensitive_variables_encryption_password = "Password01!"
	`+attributes)
}

func TestOfflinePackageDropDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testOfflinePackageDropDeploymentTargetMigration(t, `
			destination {
				destination_type = "FileSystem"
				drop_folder_path = "C:\\Drop"
			}
	`+deploymentTargetMigrationSharedAttributes)
}

// The destination is left out, for which 1.22.1 stored the server's default destination.
func TestOfflinePackageDropDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testOfflinePackageDropDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestOfflinePackageDropDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testOfflinePackageDropDeploymentTargetMigration(t, deploymentTargetMigrationZeroAttributes)
}

func TestOfflinePackageDropDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_offline_package_drop_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_offline_package_drop_deployment_targets.missing.offline_package_drop_deployment_targets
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
