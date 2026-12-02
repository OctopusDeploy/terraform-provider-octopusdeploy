package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestPollingSubscriptionIdResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	testPollingSubscriptionIdMigration(t, `
resource "octopusdeploy_polling_subscription_id" "subscription" {
  dependencies = {
    project_id     = "Projects-1"
    environment_id = "Environments-1"
  }
}`)
}

func TestPollingSubscriptionIdResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	testPollingSubscriptionIdMigration(t, `
resource "octopusdeploy_polling_subscription_id" "subscription" {}`)
}

// The SDK stored null for dependencies = {}. The Plugin Framework keeps null and {} apart, so the upgrade plans an
// in-place update to {}, but it must not replace the resource.
func TestPollingSubscriptionIdResource_UpgradeFromSDK_ToPluginFramework_EmptyDependencies(t *testing.T) {
	testPollingSubscriptionIdMigrationWithPlanChecks(t, `
resource "octopusdeploy_polling_subscription_id" "subscription" {
  dependencies = {}
}`, plancheck.ExpectResourceAction(pollingSubscriptionIdAddress, plancheck.ResourceActionUpdate))
}

const pollingSubscriptionIdAddress = "octopusdeploy_polling_subscription_id.subscription"

// The ID is generated locally, so the upgrade must keep it: a new ID would break the tentacles that use it.
func testPollingSubscriptionIdMigration(t *testing.T, config string) {
	testPollingSubscriptionIdMigrationWithPlanChecks(t, config, plancheck.ExpectEmptyPlan())
}

func testPollingSubscriptionIdMigrationWithPlanChecks(t *testing.T, config string, planChecks ...plancheck.PlanCheck) {
	useRegistryProviders(t)

	const address = pollingSubscriptionIdAddress
	var id, pollingURI string

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check: func(s *terraform.State) error {
					attributes := s.RootModule().Resources[address].Primary.Attributes
					id, pollingURI = attributes["id"], attributes["polling_uri"]
					if id == "" || pollingURI != "poll://"+id+"/" {
						return fmt.Errorf("unexpected id %q and polling_uri %q", id, pollingURI)
					}
					return nil
				},
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: planChecks,
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(address, "id", &id),
					resource.TestCheckResourceAttrPtr(address, "polling_uri", &pollingURI),
				),
			},
		},
	})
}
