package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Feeds the data source's attributes into terraform_data, which plans a change if any of them differ after upgrading.
// The id holds a timestamp that changes on every read, so it is left out.
func TestWorkerPoolsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_static_worker_pool" "pool" {
  name        = "%[1]s"
  description = "Static worker pool %[1]s"
  sort_order  = 7
}

data "octopusdeploy_worker_pools" "filtered" {
  ids          = [octopusdeploy_static_worker_pool.pool.id]
  name         = octopusdeploy_static_worker_pool.pool.name
  partial_name = octopusdeploy_static_worker_pool.pool.name
  skip         = 0
  take         = 10
  space_id     = "%[2]s"
}

# Every pool in the space, including the space's own Default Worker Pool.
data "octopusdeploy_worker_pools" "all" {
  depends_on = [octopusdeploy_static_worker_pool.pool]
}

resource "terraform_data" "worker_pools" {
  input = {
    filtered = {
      ids          = data.octopusdeploy_worker_pools.filtered.ids
      name         = data.octopusdeploy_worker_pools.filtered.name
      partial_name = data.octopusdeploy_worker_pools.filtered.partial_name
      skip         = data.octopusdeploy_worker_pools.filtered.skip
      take         = data.octopusdeploy_worker_pools.filtered.take
      space_id     = data.octopusdeploy_worker_pools.filtered.space_id
      worker_pools = data.octopusdeploy_worker_pools.filtered.worker_pools
    }
    all = {
      space_id     = data.octopusdeploy_worker_pools.all.space_id
      worker_pools = data.octopusdeploy_worker_pools.all.worker_pools
    }
  }
}`, name, space.ID)

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_worker_pools.filtered", "worker_pools.#", "1"),
					resource.TestCheckResourceAttr("data.octopusdeploy_worker_pools.all", "worker_pools.#", "2"),
				),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_worker_pools.filtered", "worker_pools.#", "1"),
					resource.TestCheckResourceAttr("data.octopusdeploy_worker_pools.filtered", "worker_pools.0.worker_pool_type", "StaticWorkerPool"),
					resource.TestCheckResourceAttr("data.octopusdeploy_worker_pools.all", "worker_pools.#", "2"),
				),
			},
		},
	})
}
