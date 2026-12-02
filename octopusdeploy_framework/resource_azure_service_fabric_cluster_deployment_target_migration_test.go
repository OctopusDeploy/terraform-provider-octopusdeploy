package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func testAzureServiceFabricClusterDeploymentTargetMigration(t *testing.T, attributes string) {
	testDeploymentTargetMigration(t, "octopusdeploy_azure_service_fabric_cluster_deployment_target", deploymentTargetMigrationDependencies, `
			connection_endpoint = "fabric.example.com:19000"
	`+attributes)
}

func TestAzureServiceFabricClusterDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureServiceFabricClusterDeploymentTargetMigration(t, `
			security_mode                 = "SecureAzureAD"
			server_certificate_thumbprint = "8A7E6157A34158EDA1B5127CB027B2A267760A4F"
			aad_credential_type           = "UserCredential"
			aad_user_credential_username  = "fabric-user"
			aad_user_credential_password  = "fabric-password"
			aad_client_credential_secret  = "client-secret"
			certificate_store_location    = "LocalMachine"
			certificate_store_name        = "My"
			client_certificate_variable   = "Certificates-1"
	`+deploymentTargetMigrationSharedAttributes)
}

func TestAzureServiceFabricClusterDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureServiceFabricClusterDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestAzureServiceFabricClusterDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testAzureServiceFabricClusterDeploymentTargetMigration(t, `
			aad_user_credential_password = ""
	`+deploymentTargetMigrationZeroAttributes)
}

func TestAzureServiceFabricClusterDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_azure_service_fabric_cluster_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_azure_service_fabric_cluster_deployment_targets.missing.azure_service_fabric_cluster_deployment_targets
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
