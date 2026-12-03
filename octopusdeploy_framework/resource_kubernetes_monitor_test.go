package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/kubernetesmonitors"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployKubernetesMonitor(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_kubernetes_monitor." + localName
	target := "octopusdeploy_kubernetes_agent_deployment_target." + localName
	installationID := uuid.NewString()
	newInstallationID := uuid.NewString()

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccKubernetesMonitorCheckDestroy(space),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccKubernetesMonitorConfig(space, localName, installationID, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttr(prefix, "installation_id", installationID),
					resource.TestCheckResourceAttrPair(prefix, "machine_id", target, "id"),
					resource.TestCheckResourceAttrSet(prefix, "authentication_token"),
					resource.TestCheckResourceAttrSet(prefix, "certificate_thumbprint"),
					resource.TestCheckNoResourceAttr(prefix, "preserve_authentication_token"),
					testAccKubernetesMonitorMatchesServer(space, prefix, target, installationID),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
				// The server only returns these when registering.
				ImportStateVerifyIgnore: []string{"authentication_token", "certificate_thumbprint"},
			},
			{
				// Every input forces a new registration.
				Config: testAccKubernetesMonitorConfig(space, localName, newInstallationID, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(prefix, plancheck.ResourceActionReplace)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "installation_id", newInstallationID),
					resource.TestCheckResourceAttrSet(prefix, "authentication_token"),
					testAccKubernetesMonitorMatchesServer(space, prefix, target, newInstallationID),
				),
			},
			{
				Config: testAccKubernetesMonitorConfig(space, localName, newInstallationID, "preserve_authentication_token = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(prefix, plancheck.ResourceActionReplace)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "preserve_authentication_token", "false"),
					resource.TestCheckResourceAttrSet(prefix, "authentication_token"),
					testAccKubernetesMonitorMatchesServer(space, prefix, target, newInstallationID),
				),
			},
			{
				Config: testAccKubernetesMonitorConfig(space, localName, newInstallationID, "preserve_authentication_token = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(prefix, plancheck.ResourceActionReplace)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "preserve_authentication_token", "true"),
					resource.TestCheckResourceAttrSet(prefix, "certificate_thumbprint"),
					testAccKubernetesMonitorMatchesServer(space, prefix, target, newInstallationID),
				),
			},
			{
				// Removing the optional attribute registers again.
				Config: testAccKubernetesMonitorConfig(space, localName, newInstallationID, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(prefix, "preserve_authentication_token"),
					resource.TestCheckResourceAttrSet(prefix, "authentication_token"),
					testAccKubernetesMonitorMatchesServer(space, prefix, target, newInstallationID),
				),
			},
		},
	})
}

func TestAccOctopusDeployKubernetesMonitorRejectsOtherTargets(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_kubernetes_monitor" "%s" {
  installation_id = "not-a-uuid"
  machine_id      = "Machines-1"
}
`, localName),
				ExpectError: regexp.MustCompile(`must be a valid UUID`),
			},
			{
				Config: space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "%[1]s" {
  name = "kubernetes-monitor-%[1]s"
}

resource "octopusdeploy_cloud_region_deployment_target" "%[1]s" {
  name         = "kubernetes-monitor-%[1]s"
  environments = [octopusdeploy_environment.%[1]s.id]
  roles        = ["cloud"]
}

resource "octopusdeploy_kubernetes_monitor" "%[1]s" {
  installation_id = "%[2]s"
  machine_id      = octopusdeploy_cloud_region_deployment_target.%[1]s.id
}
`, localName, uuid.NewString()),
				ExpectError: regexp.MustCompile(`must reference a Kubernetes Agent deployment target`),
			},
		},
	})
}

// testAccKubernetesMonitorMatchesServer reads the monitor back through the API.
func testAccKubernetesMonitorMatchesServer(space *TestSpace, prefix, target, installationID string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[prefix]
		if !ok {
			return fmt.Errorf("not found: %s", prefix)
		}
		machineID := s.RootModule().Resources[target].Primary.ID

		response, err := kubernetesmonitors.GetByID(space.Client, space.ID, rs.Primary.ID)
		if err != nil {
			return err
		}
		monitor := response.Resource
		if monitor.MachineID != machineID {
			return fmt.Errorf("machine: got %q, want %q", monitor.MachineID, machineID)
		}
		if monitor.InstallationID == nil || !strings.EqualFold(monitor.InstallationID.String(), installationID) {
			return fmt.Errorf("installation ID: got %v, want %s", monitor.InstallationID, installationID)
		}
		return nil
	}
}

func testAccKubernetesMonitorCheckDestroy(space *TestSpace) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "octopusdeploy_kubernetes_monitor" {
				continue
			}
			_, err := kubernetesmonitors.GetByID(space.Client, space.ID, rs.Primary.ID)
			if err == nil {
				return fmt.Errorf("kubernetes monitor (%s) still exists", rs.Primary.ID)
			}
			if apiError, ok := err.(*core.APIError); !ok || apiError.StatusCode != 404 {
				return fmt.Errorf("checking kubernetes monitor (%s): %w", rs.Primary.ID, err)
			}
		}
		return nil
	}
}

func testAccKubernetesMonitorConfig(space *TestSpace, localName, installationID, extra string) string {
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "%[1]s" {
  name = "kubernetes-monitor-%[1]s"
}

resource "octopusdeploy_kubernetes_agent_deployment_target" "%[1]s" {
  name         = "kubernetes-monitor-%[1]s"
  uri          = "poll://%[4]s/"
  thumbprint   = "1234567890ABCDEF1234567890ABCDEF12345678"
  environments = [octopusdeploy_environment.%[1]s.id]
  roles        = ["k8s-agent"]
}

resource "octopusdeploy_kubernetes_monitor" "%[1]s" {
  installation_id = "%[2]s"
  machine_id      = octopusdeploy_kubernetes_agent_deployment_target.%[1]s.id
  %[3]s
}
`, localName, installationID, extra, strings.ToLower(localName))
}
