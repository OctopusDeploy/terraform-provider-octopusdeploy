package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const pollingTentacleWorkerAddress = "octopusdeploy_polling_tentacle_worker.test"

// pollingTentacleWorkerConfig returns a polling worker in the test space with a machine policy and two worker pools.
// The server accepts a made-up subscription ID and thumbprint without a running Tentacle.
func pollingTentacleWorkerConfig(space *TestSpace, attributes string) string {
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_machine_policy" "test" {
  name = "%s"
}

resource "octopusdeploy_static_worker_pool" "one" {
  name = "%s"
}

resource "octopusdeploy_static_worker_pool" "two" {
  name = "%s"
}

resource "octopusdeploy_polling_tentacle_worker" "test" {
  machine_policy_id = octopusdeploy_machine_policy.test.id
%s
}
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), attributes)
}

func TestAccOctopusDeployPollingTentacleWorker(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	// Uppercase subscription IDs, as octopusdeploy_polling_subscription_id generates; the server lowercases the host.
	minimal := pollingTentacleWorkerConfig(space, fmt.Sprintf(`
  name            = "%s"
  uri             = "poll://ABCDEF0123456789/"
  thumbprint      = "1234567890ABCDEF1234567890ABCDEF12345678"
  worker_pool_ids = [octopusdeploy_static_worker_pool.one.id]
`, name))
	full := pollingTentacleWorkerConfig(space, fmt.Sprintf(`
  name            = "%s"
  uri             = "poll://fedcba9876543210/"
  thumbprint      = "ABCDEF1234567890ABCDEF1234567890ABCDEF12"
  worker_pool_ids = [octopusdeploy_static_worker_pool.one.id, octopusdeploy_static_worker_pool.two.id]
  is_disabled     = true
  upgrade_locked  = true
`, newName))
	removed := pollingTentacleWorkerConfig(space, fmt.Sprintf(`
  name            = "%s"
  uri             = "poll://fedcba9876543210/"
  thumbprint      = "ABCDEF1234567890ABCDEF1234567890ABCDEF12"
  worker_pool_ids = [octopusdeploy_static_worker_pool.two.id]
`, newName))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: minimal,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(pollingTentacleWorkerAddress, "id"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "space_id", space.ID),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "name", name),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "uri", "poll://ABCDEF0123456789/"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "thumbprint", "1234567890ABCDEF1234567890ABCDEF12345678"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "worker_pool_ids.#", "1"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "is_disabled", "false"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "upgrade_locked", "false"),
					resource.TestCheckResourceAttrPair(pollingTentacleWorkerAddress, "machine_policy_id", "octopusdeploy_machine_policy.test", "id"),
				),
			},
			{
				// The casing difference in the URI must not show as a change.
				Config: minimal,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: full,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(pollingTentacleWorkerAddress, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "name", newName),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "uri", "poll://fedcba9876543210/"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "thumbprint", "ABCDEF1234567890ABCDEF1234567890ABCDEF12"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "worker_pool_ids.#", "2"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "is_disabled", "true"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "upgrade_locked", "true"),
				),
			},
			{
				ResourceName:      pollingTentacleWorkerAddress,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: removed,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "worker_pool_ids.#", "1"),
					resource.TestCheckResourceAttrPair(pollingTentacleWorkerAddress, "worker_pool_ids.0", "octopusdeploy_static_worker_pool.two", "id"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "is_disabled", "false"),
					resource.TestCheckResourceAttr(pollingTentacleWorkerAddress, "upgrade_locked", "false"),
				),
			},
			{
				Config: removed,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestAccOctopusDeployPollingTentacleWorkerImportUppercaseURI(t *testing.T) {
	space := NewTestSpace(t)
	config := pollingTentacleWorkerConfig(space, fmt.Sprintf(`
  name            = "%s"
  uri             = "poll://ABCDEF0123456789/"
  thumbprint      = "1234567890ABCDEF1234567890ABCDEF12345678"
  worker_pool_ids = [octopusdeploy_static_worker_pool.one.id]
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config},
			{
				// An import only has the server's lowercase URI.
				ResourceName:      pollingTentacleWorkerAddress,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected one imported state, got %d", len(states))
					}
					if uri := states[0].Attributes["uri"]; uri != "poll://abcdef0123456789/" {
						return fmt.Errorf("expected the server's URI, got %q", uri)
					}
					return nil
				},
				ImportStateVerifyIgnore: []string{"uri"},
			},
		},
	})
}

func TestAccOctopusDeployPollingTentacleWorkerDeletedOutsideTerraform(t *testing.T) {
	space := NewTestSpace(t)
	config := pollingTentacleWorkerConfig(space, fmt.Sprintf(`
  name            = "%s"
  uri             = "poll://abcdef0123456789/"
  thumbprint      = "1234567890ABCDEF1234567890ABCDEF12345678"
  worker_pool_ids = [octopusdeploy_static_worker_pool.one.id]
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)))

	testDeletedOutsideTerraform(t, config, pollingTentacleWorkerAddress, deleteFromSpace(space.ID, pollingTentacleWorkerAddress, "workers"))
}

// Importing the ID of another type of worker must report an error, not crash the provider.
func TestAccOctopusDeployPollingTentacleWorkerImportOfAnotherTypeIsRejected(t *testing.T) {
	space := NewTestSpace(t)
	other := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_machine_policy" "test" {
  name = "%s"
}

resource "octopusdeploy_static_worker_pool" "test" {
  name = "%s"
}

resource "octopusdeploy_listening_tentacle_worker" "other" {
  name              = "%s"
  machine_policy_id = octopusdeploy_machine_policy.test.id
  worker_pool_ids   = [octopusdeploy_static_worker_pool.test.id]
  uri               = "https://listening.example.com:10933/"
  thumbprint        = "1234567890ABCDEF1234567890ABCDEF12345678"
}
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))
	imported := other + `
resource "octopusdeploy_polling_tentacle_worker" "imported" {
  name              = "imported"
  machine_policy_id = octopusdeploy_machine_policy.test.id
  worker_pool_ids   = [octopusdeploy_static_worker_pool.test.id]
  uri               = "poll://abcdef0123456789/"
  thumbprint        = "1234567890ABCDEF1234567890ABCDEF12345678"
}
`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: other},
			{
				Config:       imported,
				ResourceName: "octopusdeploy_polling_tentacle_worker.imported",
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return s.RootModule().Resources["octopusdeploy_listening_tentacle_worker.other"].Primary.ID, nil
				},
				ExpectError: regexp.MustCompile(`is a TentaclePassive worker`),
			},
		},
	})
}
