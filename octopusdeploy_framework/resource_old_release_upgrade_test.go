package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Customers can upgrade straight from a release much older than 1.22.1, with state that release's SDK schema wrote.
// These tests apply a configuration with an old release, expect this build to plan no change for the resource under
// test (address), and then change it with this build. Dependencies are not checked: they are not part of this group.

func testUpgradeFromOldRelease(t *testing.T, version string, address string, checkDestroy resource.TestCheckFunc, config string, changedConfig string) {
	t.Helper()
	useRegistryProviders(t)
	t.Setenv(resource.EnvTfAccProviderNamespace, "octopusdeploy")
	noChange := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop)},
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: checkDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider(version),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks:         noChange,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   changedConfig,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   changedConfig,
				ConfigPlanChecks:         noChange,
			},
		},
	})
}

// Release 1.0.1 has no machine_package_cache_retention_policy block.
func TestMachinePolicyResource_UpgradeFromSDK_Release_1_0_1(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(description string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_machine_policy" "policy" {
  name                         = "%s"
  description                  = "%s"
  space_id                     = "%s"
  connection_retry_count_limit = 3

  machine_cleanup_policy {
    delete_machines_behavior         = "DeleteUnavailableMachines"
    delete_machines_elapsed_timespan = 1200000000000
  }

  machine_health_check_policy {
    health_check_interval = 600000000000
    health_check_type     = "RunScript"

    bash_health_check_policy {
      run_type    = "Inline"
      script_body = "echo healthy"
    }

    powershell_health_check_policy {
      run_type = "InheritFromDefault"
    }
  }

  machine_update_policy {
    calamari_update_behavior = "UpdateAlways"
    tentacle_update_behavior = "NeverUpdate"
  }
}`, name, description, space.ID)
	}

	testUpgradeFromOldRelease(t, "1.0.1", "octopusdeploy_machine_policy.policy", testAccMachinePolicyCheckDestroy, config("old release"), config("changed"))
}

// Release 1.0.1 has a container block with only feed_id and image.
func TestKubernetesClusterDeploymentTargetResource_UpgradeFromSDK_Release_1_0_1(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(targetName string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_environment" "environment" {
  name = "environment %[1]s"
}

resource "octopusdeploy_aws_account" "aws" {
  name       = "aws %[1]s"
  access_key = "access-key"
  secret_key = "secret-key"
}

resource "octopusdeploy_docker_container_registry" "feed" {
  name     = "feed %[1]s"
  feed_uri = "https://index.docker.io"
}

resource "octopusdeploy_kubernetes_cluster_deployment_target" "target" {
  name         = "%[2]s"
  environments = [octopusdeploy_environment.environment.id]
  roles        = ["api", "web"]
  cluster_url  = "https://example.com"
  namespace    = "default"

  aws_account_authentication {
    account_id   = octopusdeploy_aws_account.aws.id
    cluster_name = "aws-cluster"
  }

  container {
    feed_id = octopusdeploy_docker_container_registry.feed.id
    image   = "octopusdeploy/worker-tools"
  }
}`, name, targetName)
	}

	testUpgradeFromOldRelease(t, "1.0.1", "octopusdeploy_kubernetes_cluster_deployment_target.target", testAccDeploymentTargetsDestroyed("octopusdeploy_kubernetes_cluster_deployment_target"), config("target "+name), config("renamed "+name))
}

func TestListeningTentacleDeploymentTargetResource_UpgradeFromSDK_Release_0_43_3(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(targetName string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_environment" "environment" {
  name = "environment %[1]s"
}

resource "octopusdeploy_listening_tentacle_deployment_target" "target" {
  name         = "%[2]s"
  environments = [octopusdeploy_environment.environment.id]
  roles        = ["api", "web"]
  tentacle_url = "https://example.com:10933/"
  thumbprint   = "96203ED84246201C26A2F4360D7CBC36AC1D232D"
}`, name, targetName)
	}

	testUpgradeFromOldRelease(t, "0.43.3", "octopusdeploy_listening_tentacle_deployment_target.target", testAccDeploymentTargetsDestroyed("octopusdeploy_listening_tentacle_deployment_target"), config("target "+name), config("renamed "+name))
}

func TestUserRoleResource_UpgradeFromSDK_Release_0_43_3(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(description string) string {
		return fmt.Sprintf(`
resource "octopusdeploy_user_role" "role" {
  name                       = "%s"
  description                = "%s"
  granted_space_permissions  = ["AccountView", "EnvironmentView"]
  granted_system_permissions = ["SpaceView"]
}`, name, description)
	}

	testUpgradeFromOldRelease(t, "0.43.3", "octopusdeploy_user_role.role", testAccUserRoleCheckDestroy, config("old release"), config("changed"))
}
