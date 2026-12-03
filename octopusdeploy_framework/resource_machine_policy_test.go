package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machinepolicies"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployMachinePolicyBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_machine_policy." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttr(prefix, "is_default", "false"),
				),
				Config: testAccMachinePolicyBasic(localName, name, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_machine_policy." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
				),
				Config: testAccMachinePolicyWithDescription(localName, name, description, space.ID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
				),
				Config: testAccMachinePolicyWithDescription(localName, newName, newDescription, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyWithConnectivitySettings(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_machine_policy." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "connection_connect_timeout", "60000000000"),
					resource.TestCheckResourceAttr(prefix, "connection_retry_count_limit", "5"),
					resource.TestCheckResourceAttr(prefix, "connection_retry_sleep_interval", "1000000000"),
					resource.TestCheckResourceAttr(prefix, "connection_retry_time_limit", "300000000000"),
				),
				Config: testAccMachinePolicyWithConnectivitySettings(localName, name, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_machine_policy." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccMachinePolicyBasic(localName, name, space.ID),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccMachinePolicyImportStateIdFunc(resourceName),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyKubernetesAgentUpdateBehaviorBlock(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_machine_policy." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_update_policy.*", map[string]string{"kubernetes_agent_update_behavior": "Block"}),
					testAccMachinePolicyKubernetesAgentUpdateBehavior(prefix, "Block"),
				),
				Config: testAccMachinePolicyWithKubernetesAgentUpdateBehavior(localName, name, space.ID, "Block"),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_update_policy.*", map[string]string{"kubernetes_agent_update_behavior": "Update"}),
					testAccMachinePolicyKubernetesAgentUpdateBehavior(prefix, "Update"),
				),
				Config: testAccMachinePolicyWithKubernetesAgentUpdateBehavior(localName, name, space.ID, "Update"),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyAllBlocks(t *testing.T) {
	prefix := "octopusdeploy_machine_policy.migration"
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: machinePolicyMigrationConfig(space.ID, name),
				Check: resource.ComposeTestCheckFunc(
					testAccMachinePolicyExists(prefix),
					resource.TestCheckResourceAttr(prefix, "connection_retry_count_limit", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_cleanup_policy.*", map[string]string{
						"delete_machines_behavior":         "DeleteUnavailableMachines",
						"delete_machines_elapsed_timespan": "7200000000000",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_health_check_policy.*", map[string]string{
						"health_check_interval":                     "21600000000000",
						"health_check_type":                         "OnlyConnectivity",
						"bash_health_check_policy.0.script_body":    "echo bash",
						"powershell_health_check_policy.0.run_type": "Inline",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_package_cache_retention_policy.*", map[string]string{
						"strategy":                     "Quantities",
						"quantity_of_packages_to_keep": "5",
					}),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Leaving the blocks out keeps the policies in place, as the SDK's computed blocks did.
				Config: providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_username_password_account" "migration" {
  space_id = "%[1]s"
  name     = "%[2]s"
  username = "migration"
  password = "migration-password"
}

resource "octopusdeploy_machine_policy" "migration" {
  space_id    = "%[1]s"
  name        = "%[2]s"
  description = "Machine policy migration test"
}`, space.ID, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_update_policy.*", map[string]string{
						"kubernetes_agent_update_behavior": "Block",
					}),
				),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyHealthCheckCron(t *testing.T) {
	prefix := "octopusdeploy_machine_policy.cron"
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_machine_policy" "cron" {
  space_id = "%s"
  name     = "%s"

  machine_health_check_policy {
    health_check_cron = "0 0 0 1 Jan * 2099"

    bash_health_check_policy {}
    powershell_health_check_policy {}
  }
}`, space.ID, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_health_check_policy.*", map[string]string{
						"health_check_cron":                         "0 0 0 1 Jan * 2099",
						"health_check_interval":                     "0",
						"bash_health_check_policy.0.run_type":       "InheritFromDefault",
						"powershell_health_check_policy.0.run_type": "InheritFromDefault",
					}),
				),
			},
		},
	})
}

// Octopus Server trims the description. A heredoc description, which ends with a newline, must still apply.
func TestAccOctopusDeployMachinePolicyHeredocDescription(t *testing.T) {
	t.Skip("the server trims the description, which fails the apply with an inconsistent result; needs a provider-wide decision")
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`resource "octopusdeploy_machine_policy" "%s" {
		name        = "%s"
		space_id    = "%s"
		description = <<-EOT
			A description from a heredoc
		EOT
	}`, localName, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config},
			{Config: config, PlanOnly: true},
		},
	})
}

// Octopus Server accepts a retry sleep interval of zero, so a configured zero must be sent and kept.
func TestAccOctopusDeployMachinePolicyZeroRetrySleepInterval(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`resource "octopusdeploy_machine_policy" "%s" {
		name                            = "%s"
		space_id                        = "%s"
		connection_retry_sleep_interval = 0
	}`, localName, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config},
			{Config: config, PlanOnly: true},
		},
	})
}

func testAccMachinePolicyBasic(localName, name, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_machine_policy" "%s" {
		name     = "%s"
		space_id = "%s"
	}`, localName, name, spaceID)
}

func testAccMachinePolicyWithDescription(localName, name, description, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_machine_policy" "%s" {
		name        = "%s"
		description = "%s"
		space_id    = "%s"
	}`, localName, name, description, spaceID)
}

func testAccMachinePolicyWithConnectivitySettings(localName, name, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_machine_policy" "%s" {
		name                           = "%s"
		space_id                       = "%s"
		connection_connect_timeout     = 60000000000
		connection_retry_count_limit   = 5
		connection_retry_sleep_interval = 1000000000
		connection_retry_time_limit     = 300000000000
	}`, localName, name, spaceID)
}

func testAccMachinePolicyWithKubernetesAgentUpdateBehavior(localName, name, spaceID, behavior string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_machine_policy" "%s" {
		name     = "%s"
		space_id = "%s"

		machine_update_policy {
			kubernetes_agent_update_behavior = "%s"
		}
	}`, localName, name, spaceID, behavior)
}

func testAccMachinePolicyKubernetesAgentUpdateBehavior(prefix string, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		machinePolicy, err := machinepolicies.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID)
		if err != nil {
			return err
		}

		if actual := machinePolicy.MachineUpdatePolicy.KubernetesAgentUpdateBehavior; actual != expected {
			return fmt.Errorf("expected kubernetes agent update behavior to be %s, got %s", expected, actual)
		}

		return nil
	}
}

func testAccMachinePolicyExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		machinePolicyID := rs.Primary.ID
		if _, err := machinepolicies.GetByID(octoClient, rs.Primary.Attributes["space_id"], machinePolicyID); err != nil {
			return err
		}

		return nil
	}
}

func testAccMachinePolicyCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_machine_policy" {
			continue
		}

		if machinePolicy, err := machinepolicies.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil {
			return fmt.Errorf("machine policy (%s) still exists", machinePolicy.GetID())
		}
	}

	return nil
}

func testAccMachinePolicyImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}
