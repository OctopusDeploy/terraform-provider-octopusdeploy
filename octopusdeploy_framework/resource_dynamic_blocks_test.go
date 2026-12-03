package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Blocks the SDK computed are now kept as configured. These tests build them with dynamic blocks whose for_each is not
// known until apply, and check that the apply keeps every block and the next plan is empty.

func TestAccKubernetesClusterDeploymentTargetDynamicBlocks(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_kubernetes_cluster_deployment_target.target"
	authentication := `
			dynamic "aws_account_authentication" {
				for_each = toset([octopusdeploy_aws_account.target.id])
				content {
					account_id   = aws_account_authentication.value
					cluster_name = "aws-cluster"
				}
			}`

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccDeploymentTargetsDestroyed("octopusdeploy_kubernetes_cluster_deployment_target"),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: kubernetesClusterTargetConfig(name, authentication),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "aws_account_authentication.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "aws_account_authentication.0.cluster_name", "aws-cluster"),
					resource.TestCheckResourceAttr(resourceName, "container.#", "1"),
				),
			},
		},
	})
}

func TestAccOfflinePackageDropDeploymentTargetDynamicDestination(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_offline_package_drop_deployment_target.target"
	config := fmt.Sprintf(`
		resource "octopusdeploy_environment" "target" {
			name = "environment %[1]s"
		}

		resource "octopusdeploy_offline_package_drop_deployment_target" "target" {
			name                                    = "offline %[1]s"
			environments                            = [octopusdeploy_environment.target.id]
			roles                                   = ["offline"]
			applications_directory                  = "C:\\Applications"
			working_directory                       = "C:\\Octopus"
			sensitive_variables_encryption_password = "password"

			dynamic "destination" {
				for_each = toset([octopusdeploy_environment.target.id])
				content {
					destination_type = "FileSystem"
					drop_folder_path = "C:\\Drop\\${destination.value}"
				}
			}
		}`, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccDeploymentTargetsDestroyed("octopusdeploy_offline_package_drop_deployment_target"),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.destination_type", "FileSystem"),
				),
			},
		},
	})
}

func TestAccOctopusDeployMachinePolicyDynamicBlocks(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_machine_policy." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
		resource "octopusdeploy_environment" "unknown" {
			name = "environment %[2]s"
		}

		resource "octopusdeploy_machine_policy" "%[1]s" {
			name     = "%[2]s"
			space_id = "%[3]s"

			dynamic "machine_cleanup_policy" {
				for_each = toset([octopusdeploy_environment.unknown.id])
				content {
					delete_machines_behavior         = "DeleteUnavailableMachines"
					delete_machines_elapsed_timespan = 1200000000000
				}
			}

			dynamic "machine_health_check_policy" {
				for_each = toset([octopusdeploy_environment.unknown.id])
				content {
					health_check_interval = 600000000000

					bash_health_check_policy {
						run_type = "OnlyConnectivity"
					}

					powershell_health_check_policy {
						run_type = "OnlyConnectivity"
					}
				}
			}
		}`, localName, name, space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccMachinePolicyCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "machine_cleanup_policy.#", "1"),
					resource.TestCheckResourceAttr(prefix, "machine_health_check_policy.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(prefix, "machine_cleanup_policy.*", map[string]string{
						"delete_machines_behavior": "DeleteUnavailableMachines",
					}),
				),
			},
		},
	})
}
