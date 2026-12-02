package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The tentacle_version_details block is not configured: like endpoint, 1.22.1 filled it in from the API and it is now
// kept only as configured. certificate_signature_algorithm is only set to "": the server does not store it for
// polling tentacles, so 1.22.1 plans a change on every run when it holds a value.
func testPollingTentacleDeploymentTargetMigration(t *testing.T, attributes string) {
	testDeploymentTargetMigration(t, "octopusdeploy_polling_tentacle_deployment_target", deploymentTargetMigrationDependencies, fmt.Sprintf(`
			tentacle_url = "poll://%s/"
			thumbprint   = "9B7E6157A34158EDA1B5127CB027B2A267760A4F"
	`, acctest.RandStringFromCharSet(20, "abcdefghijklmnopqrstuvwxyz"))+attributes)
}

func TestPollingTentacleDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testPollingTentacleDeploymentTargetMigration(t, deploymentTargetMigrationSharedAttributes)
}

func TestPollingTentacleDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testPollingTentacleDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestPollingTentacleDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testPollingTentacleDeploymentTargetMigration(t, `
			certificate_signature_algorithm = ""
	`+deploymentTargetMigrationZeroAttributes)
}

func TestPollingTentacleDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_polling_tentacle_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_polling_tentacle_deployment_targets.missing.polling_tentacle_deployment_targets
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
