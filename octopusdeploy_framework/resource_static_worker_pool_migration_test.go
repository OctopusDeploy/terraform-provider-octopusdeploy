package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workerpools"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestStaticWorkerPoolResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := staticWorkerPoolMigrationConfig(space.ID, name, true)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccStaticWorkerPoolMigrationCheckDestroy(space.ID),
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
			{
				// The server refuses to delete or unset the default worker pool, so hand the default back to the
				// space's own pool before destroying.
				PreConfig:                func() { restoreDefaultWorkerPool(t, space.ID) },
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   staticWorkerPoolMigrationConfig(space.ID, name, false),
				Check:                    resource.TestCheckResourceAttr("octopusdeploy_static_worker_pool.pool", "is_default", "false"),
			},
		},
	})
}

// The SDK stored "" and false for the unconfigured description and is_default; upgrading must not plan to null them.
func TestStaticWorkerPoolResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_static_worker_pool" "pool" {
  name = "%s"
}`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccStaticWorkerPoolMigrationCheckDestroy(space.ID),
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

func staticWorkerPoolMigrationConfig(spaceID, name string, isDefault bool) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_static_worker_pool" "pool" {
  name        = "%[1]s"
  description = "Static worker pool %[1]s"
  is_default  = %[2]v
  sort_order  = 7
  space_id    = "%[3]s"
}`, name, isDefault, spaceID)
}

func testAccStaticWorkerPoolMigrationCheckDestroy(spaceID string) resource.TestCheckFunc {
	return testAccWorkerPoolCheckDestroyInSpace("octopusdeploy_static_worker_pool", spaceID)
}

// restoreDefaultWorkerPool makes the space's built-in "Default Worker Pool" the default again.
func restoreDefaultWorkerPool(t *testing.T, spaceID string) {
	t.Helper()

	pools, err := workerpools.Get(octoClient, spaceID, workerpools.WorkerPoolsQuery{PartialName: "Default Worker Pool"})
	if err != nil {
		t.Fatalf("unable to find the default worker pool in %s: %s", spaceID, err)
	}

	for _, pool := range pools.Items {
		if pool.GetName() != "Default Worker Pool" {
			continue
		}

		pool.SetIsDefault(true)
		if _, err := workerpools.Update(octoClient, pool); err != nil {
			t.Fatalf("unable to make %s the default worker pool: %s", pool.GetID(), err)
		}
		return
	}

	t.Fatalf("space %s has no Default Worker Pool", spaceID)
}

func testAccWorkerPoolCheckDestroyInSpace(resourceType, spaceID string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}

			if workerPool, err := workerpools.GetByID(octoClient, spaceID, rs.Primary.ID); err == nil {
				return fmt.Errorf("worker pool (%s) still exists", workerPool.GetID())
			}
		}

		return nil
	}
}
