package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestKubernetesAgentDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	// The URI is uppercase while the server stores it lowercase, which 1.22.1 suppressed and the Framework keeps.
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_kubernetes_agent_deployment_target" "target" {
			name               = "kubernetes agent %[1]s"
			uri                = "poll://ABCDEF0123456789/"
			thumbprint         = "1234567890ABCDEF1234567890ABCDEF12345678"
			communication_mode = "Polling"
			default_namespace  = "production"
			upgrade_locked     = true
			%[2]s
		}`, name, deploymentTargetMigrationSharedAttributes)

	testKubernetesAgentDeploymentTargetMigration(t, config)
}

func TestKubernetesAgentDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_kubernetes_agent_deployment_target" "target" {
			name         = "kubernetes agent %[1]s"
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
			uri          = "poll://abcdef0123456789/"
			thumbprint   = "1234567890ABCDEF1234567890ABCDEF12345678"

			# Release 1.22.1 does not read the target back after create, so unset tenants and tenant_tags stay unknown
			# until the next refresh and its own plan right after apply is not empty. The Framework reads them on create.
			tenants     = []
			tenant_tags = []
		}`, name)

	testKubernetesAgentDeploymentTargetMigration(t, config)
}

func testKubernetesAgentDeploymentTargetMigration(t *testing.T, config string) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_kubernetes_agent_deployment_target"),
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

func TestKubernetesAgentDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_kubernetes_agent_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_kubernetes_agent_deployment_targets.missing.kubernetes_agent_deployment_targets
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
