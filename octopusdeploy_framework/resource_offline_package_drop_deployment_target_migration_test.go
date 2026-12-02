package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// One target configures destination, the other leaves it out, for which 1.22.1 stored the server's default
// destination.
func TestOfflinePackageDropDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_offline_package_drop_deployment_target" "target" {
			name                   = "offline %[1]s"
			applications_directory = "C:\\Applications"
			working_directory      = "C:\\Octopus"

			sensitive_variables_encryption_password = "Password01!"

			destination {
				destination_type = "FileSystem"
				drop_folder_path = "C:\\Drop"
			}
			%[2]s
		}

		resource "octopusdeploy_offline_package_drop_deployment_target" "default_destination" {
			name                   = "offline default %[1]s"
			environments           = [octopusdeploy_environment.target.id]
			roles                  = ["migration-role-a"]
			applications_directory = "C:\\Applications"
			working_directory      = "C:\\Octopus"

			sensitive_variables_encryption_password = "Password01!"
		}`, name, deploymentTargetMigrationSharedAttributes)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_offline_package_drop_deployment_target"),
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
