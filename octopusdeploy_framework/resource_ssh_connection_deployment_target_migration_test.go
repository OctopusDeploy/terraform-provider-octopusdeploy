package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func testSSHConnectionDeploymentTargetMigration(t *testing.T, attributes string) {
	dependencies := func(name string) string {
		return deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_ssh_key_account" "target" {
			name             = "ssh %[1]s"
			username         = "testuser"
			private_key_file = "-----BEGIN OPENSSH PRIVATE KEY-----\\nb3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAABAAAAFwAAAAdzc2gtcn\\n-----END OPENSSH PRIVATE KEY-----"
		}

		resource "octopusdeploy_machine_proxy" "target" {
			name     = "proxy %[1]s"
			host     = "proxy.example.com"
			port     = 3128
			username = "proxy-user"
			password = "proxy-password"
		}`, name)
	}
	testDeploymentTargetMigration(t, "octopusdeploy_ssh_connection_deployment_target", dependencies, `
			host        = "ssh.example.com"
			fingerprint = "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"
			account_id  = octopusdeploy_ssh_key_account.target.id
	`+attributes)
}

func TestSSHConnectionDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testSSHConnectionDeploymentTargetMigration(t, `
			port                  = 2222
			dot_net_core_platform = "linux-x64"
			proxy_id              = octopusdeploy_machine_proxy.target.id
	`+deploymentTargetMigrationSharedAttributes)
}

func TestSSHConnectionDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testSSHConnectionDeploymentTargetMigration(t, `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
	`)
}

func TestSSHConnectionDeploymentTargetResourceZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testSSHConnectionDeploymentTargetMigration(t, `
			dot_net_core_platform = ""
			proxy_id              = ""
	`+deploymentTargetMigrationZeroAttributes)
}

func TestSSHConnectionDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_ssh_connection_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_ssh_connection_deployment_targets.missing.ssh_connection_deployment_targets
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
