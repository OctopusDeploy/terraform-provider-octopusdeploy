package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAzureServiceFabricClusterDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_service_fabric_cluster_deployment_target" "target" {
			name                          = "fabric %[1]s"
			connection_endpoint           = "fabric.example.com:19000"
			security_mode                 = "SecureAzureAD"
			server_certificate_thumbprint = "8A7E6157A34158EDA1B5127CB027B2A267760A4F"
			aad_credential_type           = "UserCredential"
			aad_user_credential_username  = "fabric-user"
			aad_user_credential_password  = "fabric-password"
			aad_client_credential_secret  = "client-secret"
			certificate_store_location    = "LocalMachine"
			certificate_store_name        = "My"
			client_certificate_variable   = "Certificates-1"
			%[2]s
		}`, name, deploymentTargetMigrationSharedAttributes)

	testAzureServiceFabricClusterDeploymentTargetMigration(t, config)
}

func TestAzureServiceFabricClusterDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_service_fabric_cluster_deployment_target" "target" {
			name                = "fabric %[1]s"
			environments        = [octopusdeploy_environment.target.id]
			roles               = ["migration-role"]
			connection_endpoint = "fabric.example.com:19000"
		}`, name)

	testAzureServiceFabricClusterDeploymentTargetMigration(t, config)
}

func testAzureServiceFabricClusterDeploymentTargetMigration(t *testing.T, config string) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_azure_service_fabric_cluster_deployment_target"),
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
