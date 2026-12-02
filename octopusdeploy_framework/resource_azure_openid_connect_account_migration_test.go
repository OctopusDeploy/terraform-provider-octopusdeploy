package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// Release 1.22.1 never sent azure_environment or audience to the API, so azure_environment is left out and audience
// is the server's default in every test; anything else gives that release a diff on every plan.
func TestAzureOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	prefix := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()
	testAccountMigration(t, "octopusdeploy_azure_openid_connect", func(name string) string {
		return accountMigrationScopeConfig(space.ID, prefix) + fmt.Sprintf(`
resource "octopusdeploy_azure_openid_connect" "account" {
  name                              = "%s"
  description                       = "Azure OpenID Connect account migration test"
  space_id                          = "%s"
  application_id                    = "%s"
  tenant_id                         = "%s"
  subscription_id                   = "%s"
  audience                          = "api://AzureADTokenExchange"
  authentication_endpoint           = "https://login.microsoftonline.com/"
  resource_manager_endpoint         = "https://management.azure.com/"
  execution_subject_keys            = ["space", "project"]
  health_subject_keys               = ["target"]
  account_test_subject_keys         = ["type"]
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID, applicationID, tenantID, subscriptionID)
	})
}

func TestAzureOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()
	testAccountMigration(t, "octopusdeploy_azure_openid_connect", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_azure_openid_connect" "account" {
  name            = "%s"
  application_id  = "%s"
  tenant_id       = "%s"
  subscription_id = "%s"
  audience        = "api://AzureADTokenExchange"
}`, name, applicationID, tenantID, subscriptionID)
	})
}

// The endpoints cannot be set to "": both versions require an https URL.
func TestAzureOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()
	testAccountMigration(t, "octopusdeploy_azure_openid_connect", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_azure_openid_connect" "account" {
  name                      = "%s"
  application_id            = "%s"
  tenant_id                 = "%s"
  subscription_id           = "%s"
  audience                  = "api://AzureADTokenExchange"
  description               = ""
  execution_subject_keys    = []
  health_subject_keys       = []
  account_test_subject_keys = []
  environments              = []
  tenants                   = []
  tenant_tags               = []
}`, name, applicationID, tenantID, subscriptionID)
	})
}
