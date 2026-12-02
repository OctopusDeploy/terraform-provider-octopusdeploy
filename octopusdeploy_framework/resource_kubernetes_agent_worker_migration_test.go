package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestKubernetesAgentWorkerResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := kubernetesAgentWorkerMigrationConfig(space.ID, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccKubernetesAgentWorkerCheckDestroy,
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

func TestKubernetesAgentWorkerResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_static_worker_pool" "migration" {
  name = "%[1]s"
}

resource "octopusdeploy_kubernetes_agent_worker" "migration" {
  name            = "%[1]s"
  uri             = "poll://abcdef0123456789/"
  thumbprint      = "1234567890ABCDEF1234567890ABCDEF12345678"
  worker_pool_ids = [octopusdeploy_static_worker_pool.migration.id]
}
`, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccKubernetesAgentWorkerCheckDestroy,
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

func TestKubernetesAgentWorkersDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := kubernetesAgentWorkerMigrationConfig(space.ID, name) + fmt.Sprintf(`
data "octopusdeploy_kubernetes_agent_workers" "migration" {
  space_id     = "%[1]s"
  ids          = [octopusdeploy_kubernetes_agent_worker.migration.id]
  name         = octopusdeploy_kubernetes_agent_worker.migration.name
  partial_name = "%[2]s"
  is_disabled  = true
  thumbprint   = octopusdeploy_kubernetes_agent_worker.migration.thumbprint
  roles        = ["ignored"]
  skip         = 0
  take         = 1
}

resource "terraform_data" "kubernetes_agent_workers" {
  input = {
    ids                      = data.octopusdeploy_kubernetes_agent_workers.migration.ids
    name                     = data.octopusdeploy_kubernetes_agent_workers.migration.name
    partial_name             = data.octopusdeploy_kubernetes_agent_workers.migration.partial_name
    is_disabled              = data.octopusdeploy_kubernetes_agent_workers.migration.is_disabled
    thumbprint               = data.octopusdeploy_kubernetes_agent_workers.migration.thumbprint
    roles                    = data.octopusdeploy_kubernetes_agent_workers.migration.roles
    skip                     = data.octopusdeploy_kubernetes_agent_workers.migration.skip
    take                     = data.octopusdeploy_kubernetes_agent_workers.migration.take
    space_id                 = data.octopusdeploy_kubernetes_agent_workers.migration.space_id
    kubernetes_agent_workers = data.octopusdeploy_kubernetes_agent_workers.migration.kubernetes_agent_workers
  }
}
`, space.ID, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccKubernetesAgentWorkerCheckDestroy,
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

// The URI uses an uppercase host, which the server stores in lowercase.
func kubernetesAgentWorkerMigrationConfig(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_static_worker_pool" "migration" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

# The server returns worker pool IDs sorted, and worker_pool_ids is a list, so create the pools in the order listed.
resource "octopusdeploy_static_worker_pool" "migration2" {
  space_id   = "%[1]s"
  name       = "%[2]s-2"
  depends_on = [octopusdeploy_static_worker_pool.migration]
}

resource "octopusdeploy_machine_policy" "migration" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_kubernetes_agent_worker" "migration" {
  space_id           = "%[1]s"
  name               = "%[2]s"
  uri                = "poll://ABCDEF0123456789/"
  thumbprint         = "1234567890ABCDEF1234567890ABCDEF12345678"
  worker_pool_ids    = [octopusdeploy_static_worker_pool.migration.id, octopusdeploy_static_worker_pool.migration2.id]
  communication_mode = "Polling"
  machine_policy_id  = octopusdeploy_machine_policy.migration.id
  upgrade_locked     = true
  is_disabled        = true
}
`, spaceID, name)
}
