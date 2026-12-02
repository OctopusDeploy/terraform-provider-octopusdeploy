package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// azure_environment is left out: release 1.22.1 never sent it to the API, so configuring it gives a diff on every plan.
func TestAzureServicePrincipalAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	prefix := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()
	testAccountMigration(t, "octopusdeploy_azure_service_principal", func(name string) string {
		return accountMigrationScopeConfig(space.ID, prefix) + fmt.Sprintf(`
resource "octopusdeploy_azure_service_principal" "account" {
  name                              = "%s"
  description                       = "Azure service principal account migration test"
  space_id                          = "%s"
  application_id                    = "%s"
  tenant_id                         = "%s"
  subscription_id                   = "%s"
  password                          = "password-value"
  authentication_endpoint           = "https://login.microsoftonline.com/"
  resource_manager_endpoint         = "https://management.azure.com/"
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID, applicationID, tenantID, subscriptionID)
	})
}

func TestAzureServicePrincipalAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()
	testAccountMigration(t, "octopusdeploy_azure_service_principal", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_azure_service_principal" "account" {
  name            = "%s"
  application_id  = "%s"
  tenant_id       = "%s"
  subscription_id = "%s"
  password        = "password-value"
}`, name, applicationID, tenantID, subscriptionID)
	})
}

// The endpoints cannot be set to "": both versions require an https URL.
func TestAzureServicePrincipalAccountResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()
	testAccountMigration(t, "octopusdeploy_azure_service_principal", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_azure_service_principal" "account" {
  name            = "%s"
  application_id  = "%s"
  tenant_id       = "%s"
  subscription_id = "%s"
  password        = "password-value"
  description     = ""
  environments    = []
  tenants         = []
  tenant_tags     = []
}`, name, applicationID, tenantID, subscriptionID)
	})
}
