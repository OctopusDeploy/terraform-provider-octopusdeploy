package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestMachinePolicyResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccMachinePolicyCheckDestroy,
		Steps: upgradeAndRollbackSteps(t,
			machinePolicyMigrationConfigWithDescription(space.ID, name, "Machine policy migration test"),
			machinePolicyMigrationConfigWithDescription(space.ID, name, "Machine policy migration test, changed"),
		),
	})
}

// The SDK computed every policy block, so a configuration that leaves them out must still plan no changes.
func TestMachinePolicyResourceWithoutBlocks_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccMachinePolicyCheckDestroy,
		Steps: upgradeAndRollbackSteps(t,
			testAccMachinePolicyBasic(localName, name, space.ID),
			testAccMachinePolicyBasic(localName, name+"renamed", space.ID),
		),
	})
}

// The SDK stored "" and 0 for optional attributes left out of the policy blocks. Setting them to those values must
// plan no changes either.
func TestMachinePolicyResourceWithZeroValues_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccMachinePolicyCheckDestroy,
		Steps: upgradeAndRollbackSteps(t,
			machinePolicyMigrationZeroValuesConfig(space.ID, name),
			machinePolicyMigrationZeroValuesConfig(space.ID, name+"renamed"),
		),
	})
}

func TestMachinePolicyResourceWithCron_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccMachinePolicyCheckDestroy,
		Steps: upgradeAndRollbackSteps(t,
			machinePolicyMigrationCronConfig(space.ID, name),
			machinePolicyMigrationCronConfig(space.ID, name+"renamed"),
		),
	})
}

func TestMachinePoliciesDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := machinePolicyMigrationConfig(space.ID, name) + fmt.Sprintf(`
data "octopusdeploy_machine_policies" "migration" {
  space_id     = "%s"
  ids          = [octopusdeploy_machine_policy.migration.id]
  partial_name = "%s"
  skip         = 0
  take         = 1
}

resource "terraform_data" "machine_policies" {
  input = {
    ids              = data.octopusdeploy_machine_policies.migration.ids
    partial_name     = data.octopusdeploy_machine_policies.migration.partial_name
    skip             = data.octopusdeploy_machine_policies.migration.skip
    space_id         = data.octopusdeploy_machine_policies.migration.space_id
    take             = data.octopusdeploy_machine_policies.migration.take
    machine_policies = data.octopusdeploy_machine_policies.migration.machine_policies
  }
}

data "octopusdeploy_machine_policies" "default" {
  partial_name = "Default"
}

resource "terraform_data" "default_machine_policies" {
  input = data.octopusdeploy_machine_policies.default.machine_policies
}
`, space.ID, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccMachinePolicyCheckDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func machinePolicyMigrationConfig(spaceID, name string) string {
	return machinePolicyMigrationConfigWithDescription(spaceID, name, "Machine policy migration test")
}

func machinePolicyMigrationConfigWithDescription(spaceID, name, description string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_username_password_account" "migration" {
  space_id = "%[1]s"
  name     = "%[2]s"
  username = "migration"
  password = "migration-password"
}

resource "octopusdeploy_machine_policy" "migration" {
  space_id                        = "%[1]s"
  name                            = "%[2]s"
  description                     = "%[3]s"
  connection_connect_timeout      = 120000000000
  connection_retry_count_limit    = 3
  connection_retry_sleep_interval = 2000000000
  connection_retry_time_limit     = 600000000000
  polling_request_queue_timeout   = 180000000000

  machine_cleanup_policy {
    delete_machines_behavior         = "DeleteUnavailableMachines"
    delete_machines_elapsed_timespan = 7200000000000
  }

  machine_connectivity_policy {
    machine_connectivity_behavior = "MayBeOfflineAndCanBeSkipped"
  }

  machine_health_check_policy {
    health_check_cron_timezone = "Australia/Brisbane"
    health_check_interval      = 21600000000000
    health_check_type          = "OnlyConnectivity"

    bash_health_check_policy {
      run_type    = "Inline"
      script_body = "echo bash"
    }

    powershell_health_check_policy {
      run_type    = "Inline"
      script_body = "Write-Host powershell"
    }
  }

  machine_update_policy {
    calamari_update_behavior         = "UpdateAlways"
    tentacle_update_account_id       = octopusdeploy_username_password_account.migration.id
    tentacle_update_behavior         = "Update"
    kubernetes_agent_update_behavior = "Block"
  }

  machine_package_cache_retention_policy {
    strategy                     = "Quantities"
    quantity_of_packages_to_keep = 5
    package_unit                 = "Items"
    quantity_of_versions_to_keep = 3
    version_unit                 = "Items"
  }
}
`, spaceID, name, description)
}

// machinePolicyMigrationZeroValuesConfig sets the optional attributes the SDK stored zero values for to those values.
// The unit attributes are left out: their validation rejects "".
func machinePolicyMigrationZeroValuesConfig(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_machine_policy" "migration" {
  space_id    = "%[1]s"
  name        = "%[2]s"
  description = ""

  machine_health_check_policy {
    health_check_cron = ""

    bash_health_check_policy {
      run_type    = "Inline"
      script_body = ""
    }

    powershell_health_check_policy {
      run_type    = "OnlyConnectivity"
      script_body = ""
    }
  }

  machine_update_policy {
    tentacle_update_account_id = ""
  }

  machine_package_cache_retention_policy {
    strategy                     = "Default"
    quantity_of_packages_to_keep = 0
    quantity_of_versions_to_keep = 0
  }
}
`, spaceID, name)
}

func machinePolicyMigrationCronConfig(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_machine_policy" "migration" {
  space_id = "%[1]s"
  name     = "%[2]s"

  # The server stores this cron with the month as a name. 1.22.1 also needs the interval of zero the server reports
  # for a cron schedule, or it plans a change on every run.
  machine_health_check_policy {
    health_check_cron     = "0 0 0 1 Jan * 2099"
    health_check_interval = 0

    bash_health_check_policy {
      run_type = "OnlyConnectivity"
    }

    powershell_health_check_policy {
      run_type = "OnlyConnectivity"
    }
  }

  machine_package_cache_retention_policy {
    strategy = "Default"
  }
}
`, spaceID, name)
}
