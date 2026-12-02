package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func testListeningTentacleDeploymentTargetMigration(t *testing.T, attributes string) {
	dependencies := func(name string) string {
		return deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_machine_proxy" "target" {
			name     = "proxy %s"
			host     = "proxy.example.com"
			port     = 3128
			username = "proxy-user"
			password = "proxy-password"
		}`, name)
	}
	// Upgrading again after a 1.22.1 apply is not checked: that apply fills tentacle_version_details in, and nothing
	// tells it apart from a configured block, so this build plans to empty it.
	testDeploymentTargetMigrationSteps(t, "octopusdeploy_listening_tentacle_deployment_target", dependencies, `
			tentacle_url = "https://listening.example.com:10933/"
			thumbprint   = "8A7E6157A34158EDA1B5127CB027B2A267760A4F"
	`+attributes, false)
}

// The tentacle_version_details block is not configured: like endpoint, 1.22.1 filled it in from the API and it is now
// kept only as configured.
func TestListeningTentacleDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testListeningTentacleDeploymentTargetMigration(t, `
			proxy_id = octopusdeploy_machine_proxy.target.id
	`+deploymentTargetMigrationSharedAttributes)
}

func TestListeningTentacleDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testListeningTentacleDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestListeningTentacleDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testListeningTentacleDeploymentTargetMigration(t, `
			proxy_id                        = ""
			certificate_signature_algorithm = ""
	`+deploymentTargetMigrationZeroAttributes)
}

func TestListeningTentacleDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_listening_tentacle_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_listening_tentacle_deployment_targets.missing.listening_tentacle_deployment_targets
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
