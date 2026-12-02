package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestDynamicWorkerPoolResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	t.Skip("Skipping dynamic worker pool test - worker images do not exist in CI environment")
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_dynamic_worker_pool" "pool" {
  name        = "%[1]s"
  worker_type = "UbuntuDefault"
  description = "Dynamic worker pool %[1]s"
  sort_order  = 7
  space_id    = "%[2]s"
}`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccWorkerPoolCheckDestroyInSpace("octopusdeploy_dynamic_worker_pool", space.ID),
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

// The SDK stored "" and false for the unconfigured description and is_default; upgrading must not plan to null them.
func TestDynamicWorkerPoolResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	t.Skip("Skipping dynamic worker pool test - worker images do not exist in CI environment")
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_dynamic_worker_pool" "pool" {
  name        = "%s"
  worker_type = "UbuntuDefault"
}`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccWorkerPoolCheckDestroyInSpace("octopusdeploy_dynamic_worker_pool", space.ID),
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
