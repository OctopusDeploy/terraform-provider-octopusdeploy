package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDynamicWorkerPoolResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	t.Skip("Skipping dynamic worker pool test - worker images do not exist in CI environment")
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_dynamic_worker_pool" "pool" {
  name        = "%[1]s"
  worker_type = "UbuntuDefault"
  description = "Dynamic worker pool %[1]s"
  sort_order  = 7
  space_id    = "%[2]s"
}`, name, space.ID)
	}
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccWorkerPoolCheckDestroyInSpace("octopusdeploy_dynamic_worker_pool", space.ID),
		Steps:        upgradeAndRollbackSteps(t, config(name), config(name+"renamed")),
	})
}

// The SDK stored "" and false for the unconfigured description and is_default; upgrading must not plan to change them.
func TestDynamicWorkerPoolResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	t.Skip("Skipping dynamic worker pool test - worker images do not exist in CI environment")
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_dynamic_worker_pool" "pool" {
  name        = "%s"
  worker_type = "UbuntuDefault"
}`, name)
	}
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccWorkerPoolCheckDestroyInSpace("octopusdeploy_dynamic_worker_pool", space.ID),
		Steps:        upgradeAndRollbackSteps(t, config(name), config(name+"renamed")),
	})
}

func TestDynamicWorkerPoolResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	t.Skip("Skipping dynamic worker pool test - worker images do not exist in CI environment")
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_dynamic_worker_pool" "pool" {
  name        = "%s"
  worker_type = "UbuntuDefault"
  description = ""
  is_default  = false
}`, name)
	}
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccWorkerPoolCheckDestroyInSpace("octopusdeploy_dynamic_worker_pool", space.ID),
		Steps:        upgradeAndRollbackSteps(t, config(name), config(name+"renamed")),
	})
}
