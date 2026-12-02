package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// One target sets every SSH attribute, the other leaves port, dot_net_core_platform and proxy_id out.
func TestSSHConnectionDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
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
		}

		resource "octopusdeploy_ssh_connection_deployment_target" "target" {
			name                  = "ssh %[1]s"
			host                  = "ssh.example.com"
			port                  = 2222
			fingerprint           = "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"
			account_id            = octopusdeploy_ssh_key_account.target.id
			dot_net_core_platform = "linux-x64"
			proxy_id              = octopusdeploy_machine_proxy.target.id
			%[2]s
		}

		resource "octopusdeploy_ssh_connection_deployment_target" "minimal" {
			name         = "ssh minimal %[1]s"
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role-a"]
			host         = "ssh-minimal.example.com"
			fingerprint  = "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"
			account_id   = octopusdeploy_ssh_key_account.target.id
		}`, name, deploymentTargetMigrationSharedAttributes)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_ssh_connection_deployment_target"),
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
