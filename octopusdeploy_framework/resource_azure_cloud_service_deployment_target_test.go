package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// azureCloudServiceUnsupported is why the Azure cloud service target tests are skipped: Azure Cloud Services (classic)
// is retired, and current Octopus Server versions reject the AzureCloudService communication style ("does not map to
// a known type").
const azureCloudServiceUnsupported = "Octopus Server no longer supports Azure cloud service targets (Azure Cloud Services is retired)"

func TestAccOctopusDeployAzureCloudServiceDeploymentTargetBasic(t *testing.T) {
	t.Skip(azureCloudServiceUnsupported)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_azure_cloud_service_deployment_target.target"

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccDeploymentTargetsDestroyed("octopusdeploy_azure_cloud_service_deployment_target"),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAzureCloudServiceDeploymentTargetMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "name", "cloud service "+name),
					resource.TestCheckResourceAttr(resourceName, "cloud_service_name", "cloud-service"),
					resource.TestCheckResourceAttr(resourceName, "storage_account_name", "storage-account"),
					resource.TestCheckResourceAttrPair(resourceName, "account_id", "octopusdeploy_azure_subscription_account.target", "id"),
					resource.TestCheckResourceAttr(resourceName, "slot", ""),
					resource.TestCheckResourceAttr(resourceName, "swap_if_possible", "false"),
				),
			},
			{
				Config: testAccAzureCloudServiceDeploymentTargetFull(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "cloud service updated "+name),
					resource.TestCheckResourceAttr(resourceName, "cloud_service_name", "cloud-service-updated"),
					resource.TestCheckResourceAttr(resourceName, "storage_account_name", "storage-account-updated"),
					resource.TestCheckResourceAttr(resourceName, "default_worker_pool_id", "WorkerPools-1"),
					resource.TestCheckResourceAttr(resourceName, "slot", "Staging"),
					resource.TestCheckResourceAttr(resourceName, "swap_if_possible", "true"),
					resource.TestCheckResourceAttr(resourceName, "use_current_instance_count", "true"),
					resource.TestCheckResourceAttr(resourceName, "is_disabled", "true"),
				),
			},
			{
				Config: testAccAzureCloudServiceDeploymentTargetMinimal(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", "cloud service "+name),
					resource.TestCheckResourceAttr(resourceName, "slot", ""),
					resource.TestCheckResourceAttr(resourceName, "swap_if_possible", "false"),
					resource.TestCheckResourceAttr(resourceName, "use_current_instance_count", "false"),
				),
			},
		},
	})
}

func TestAccOctopusDeployAzureCloudServiceDeploymentTargetImport(t *testing.T) {
	t.Skip(azureCloudServiceUnsupported)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccDeploymentTargetsDestroyed("octopusdeploy_azure_cloud_service_deployment_target"),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAzureCloudServiceDeploymentTargetFull(name),
			},
			{
				ResourceName:            "octopusdeploy_azure_cloud_service_deployment_target.target",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"has_latest_calamari", "health_status", "status_summary"},
			},
		},
	})
}

func testAccAzureCloudServiceDeploymentTargetAccount(name string) string {
	return fmt.Sprintf(`
		resource "octopusdeploy_environment" "target" {
			name = "environment %[1]s"
		}

		resource "octopusdeploy_azure_subscription_account" "target" {
			name            = "azure subscription %[1]s"
			subscription_id = "00000000-1111-2222-3333-444444444444"
		}
	`, name)
}

func testAccAzureCloudServiceDeploymentTargetMinimal(name string) string {
	return testAccAzureCloudServiceDeploymentTargetAccount(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_cloud_service_deployment_target" "target" {
			name                 = "cloud service %[1]s"
			environments         = [octopusdeploy_environment.target.id]
			roles                = ["azure-cloud-service"]
			account_id           = octopusdeploy_azure_subscription_account.target.id
			cloud_service_name   = "cloud-service"
			storage_account_name = "storage-account"
		}`, name)
}

func testAccAzureCloudServiceDeploymentTargetFull(name string) string {
	return testAccAzureCloudServiceDeploymentTargetAccount(name) + fmt.Sprintf(`
		resource "octopusdeploy_azure_cloud_service_deployment_target" "target" {
			name                       = "cloud service updated %[1]s"
			environments               = [octopusdeploy_environment.target.id]
			roles                      = ["azure-cloud-service", "production"]
			account_id                 = octopusdeploy_azure_subscription_account.target.id
			cloud_service_name         = "cloud-service-updated"
			storage_account_name       = "storage-account-updated"
			default_worker_pool_id     = "WorkerPools-1"
			slot                       = "Staging"
			swap_if_possible           = true
			use_current_instance_count = true
			is_disabled                = true
		}`, name)
}
