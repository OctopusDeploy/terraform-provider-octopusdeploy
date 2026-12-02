package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Follows HashiCorp's data source migration pattern: the data source's results feed a terraform_data resource, so any
// change in what the data source returns shows up as a planned change to that resource.
func TestAccountsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := accountsDataSourceMigrationConfig(space.ID, name)

	resource.Test(t, resource.TestCase{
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

// accountsDataSourceMigrationConfig creates accounts of several types in the space and reads them back with every
// filter of the data source. AWS OIDC accounts are left out because release 1.22.1 cannot create them.
func accountsDataSourceMigrationConfig(spaceID string, name string) string {
	return accountMigrationScopeConfig(spaceID, name) + fmt.Sprintf(`
resource "octopusdeploy_token_account" "token" {
  name                              = "%[1]s-token"
  description                       = "token account"
  space_id                          = "%[2]s"
  token                             = "token-value"
  environments                      = [octopusdeploy_environment.env1.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}

resource "octopusdeploy_username_password_account" "username_password" {
  name     = "%[1]s-username-password"
  space_id = "%[2]s"
  username = "user"
  password = "password-value"
}

resource "octopusdeploy_aws_account" "aws" {
  name       = "%[1]s-aws"
  space_id   = "%[2]s"
  access_key = "access-key"
  secret_key = "secret-key"
}

resource "octopusdeploy_azure_service_principal" "service_principal" {
  name                      = "%[1]s-service-principal"
  space_id                  = "%[2]s"
  application_id            = "%[3]s"
  tenant_id                 = "%[4]s"
  subscription_id           = "%[5]s"
  password                  = "password-value"
  authentication_endpoint   = "https://login.microsoftonline.com/"
  resource_manager_endpoint = "https://management.azure.com/"
}

resource "octopusdeploy_azure_openid_connect" "oidc" {
  name            = "%[1]s-oidc"
  space_id        = "%[2]s"
  application_id  = "%[3]s"
  tenant_id       = "%[4]s"
  subscription_id = "%[5]s"
  audience        = "api://AzureADTokenExchange"
}

resource "octopusdeploy_ssh_key_account" "ssh" {
  name             = "%[1]s-ssh"
  space_id         = "%[2]s"
  username         = "user"
  private_key_file = "private-key"
}

resource "octopusdeploy_gcp_account" "gcp" {
  name     = "%[1]s-gcp"
  space_id = "%[2]s"
  json_key = "{\"type\":\"service_account\"}"
}

data "octopusdeploy_accounts" "all" {
  space_id     = "%[2]s"
  partial_name = "%[1]s"
  skip         = 0
  take         = 20
  depends_on = [
    octopusdeploy_token_account.token,
    octopusdeploy_username_password_account.username_password,
    octopusdeploy_aws_account.aws,
    octopusdeploy_azure_service_principal.service_principal,
    octopusdeploy_azure_openid_connect.oidc,
    octopusdeploy_ssh_key_account.ssh,
    octopusdeploy_gcp_account.gcp,
  ]
}

data "octopusdeploy_accounts" "filtered" {
  space_id     = "%[2]s"
  account_type = "AzureServicePrincipal"
  ids          = [octopusdeploy_azure_service_principal.service_principal.id, octopusdeploy_token_account.token.id]
}

resource "terraform_data" "accounts" {
  input = {
    all      = data.octopusdeploy_accounts.all.accounts
    filtered = data.octopusdeploy_accounts.filtered.accounts
  }
}
`, name, spaceID, uuid.New(), uuid.New(), uuid.New())
}
