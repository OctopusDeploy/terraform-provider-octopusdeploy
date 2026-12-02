package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var kubernetesClusterTargetImportIgnore = []string{
	"has_latest_calamari",
	"health_status",
	"is_in_process",
	"operating_system",
	"shell_name",
	"shell_version",
	"status",
	"status_summary",
	"uri",
}

// Moves one target through every authentication type, with every optional attribute and the container block set, and
// imports it with each of them. Every step also checks that the plan is empty after apply.
func TestAccKubernetesClusterDeploymentTargetAuthenticationTypes(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_kubernetes_cluster_deployment_target.target"

	var steps []resource.TestStep
	for _, blockName := range []string{
		"aws_account_authentication",
		"azure_service_principal_authentication",
		"certificate_authentication",
		"gcp_account_authentication",
		"pod_authentication",
		"authentication",
	} {
		steps = append(steps,
			resource.TestStep{
				Config: kubernetesClusterTargetConfig(name, kubernetesClusterTargetAuthentications[blockName]),
				Check: resource.ComposeTestCheckFunc(
					testAccKubernetesClusterDeploymentTargetExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, blockName+".#", "1"),
					resource.TestCheckResourceAttr(resourceName, "container.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "container.0.image", "octopusdeploy/worker-tools:ubuntu.22.04"),
					resource.TestCheckResourceAttr(resourceName, "namespace", "production"),
					resource.TestCheckResourceAttr(resourceName, "skip_tls_verification", "true"),
				),
			},
			resource.TestStep{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: kubernetesClusterTargetImportIgnore,
			},
		)
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccKubernetesClusterDeploymentTargetCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps:                    steps,
	})
}

// Removing the optional attributes and the container block sends empty values, and resets them to zero values in state.
func TestAccKubernetesClusterDeploymentTargetRemovesOptionalValues(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_kubernetes_cluster_deployment_target.target"
	minimal := kubernetesClusterTargetAccounts(name) + fmt.Sprintf(`
		resource "octopusdeploy_kubernetes_cluster_deployment_target" "target" {
			name        = "kubernetes cluster updated %[1]s"
			cluster_url = "https://k8s.example.com"
			%[2]s
			%[3]s
		}`, name, deploymentTargetMigrationSharedAttributes, kubernetesClusterTargetAuthentications["aws_account_authentication"])

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccKubernetesClusterDeploymentTargetCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: kubernetesClusterTargetConfig(name, kubernetesClusterTargetAuthentications["aws_account_authentication"]),
			},
			{
				Config: minimal,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "container.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "namespace", ""),
					resource.TestCheckResourceAttr(resourceName, "skip_tls_verification", "false"),
					resource.TestCheckResourceAttr(resourceName, "aws_account_authentication.0.assume_role", "true"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: kubernetesClusterTargetImportIgnore,
			},
		},
	})
}

func TestAccKubernetesClusterDeploymentTargetRequiresOneAuthentication(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(authentication string) string {
		return fmt.Sprintf(`
			resource "octopusdeploy_kubernetes_cluster_deployment_target" "target" {
				name         = "kubernetes cluster %[1]s"
				environments = ["Environments-1"]
				roles        = ["role"]
				cluster_url  = "https://k8s.example.com"
				%[2]s
			}`, name, authentication)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      config(""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("exactly one of"),
			},
			{
				Config: config(`
					authentication {
						account_id = "Accounts-1"
					}

					pod_authentication {
						token_path = "/token"
					}`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("exactly one of"),
			},
			{
				Config: config(`
					authentication {
						account_id = "Accounts-1"
					}
					authentication {
						account_id = "Accounts-2"
					}`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("Too many authentication blocks|at most 1"),
			},
		},
	})
}
