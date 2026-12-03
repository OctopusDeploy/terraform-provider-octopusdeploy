package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Importing the ID of an account of another type must report an error, not crash the provider.
func TestAccAccountImportOfAnotherTypeIsRejected(t *testing.T) {
	targets := map[string]string{
		"octopusdeploy_aws_openid_connect_account": `
  name     = "imported"
  role_arn = "arn:aws:iam::123456789012:role/imported"`,
		"octopusdeploy_azure_openid_connect": `
  name            = "imported"
  application_id  = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id       = "00000000-0000-0000-0000-000000000003"`,
		"octopusdeploy_azure_service_principal": `
  name            = "imported"
  application_id  = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id       = "00000000-0000-0000-0000-000000000003"
  password        = "imported"`,
		"octopusdeploy_gcp_account": `
  name     = "imported"
  json_key = "eyJ0eXBlIjoic2VydmljZV9hY2NvdW50In0="`,
		"octopusdeploy_ssh_key_account": `
  name             = "imported"
  username         = "imported"
  private_key_file = "imported"`,
		"octopusdeploy_token_account": `
  name  = "imported"
  token = "imported"`,
	}

	for resourceType, attributes := range targets {
		t.Run(resourceType, func(t *testing.T) {
			space := NewTestSpace(t)
			// A username/password account: a type none of the resources above manage.
			other := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_username_password_account" "other" {
  name     = "%s"
  username = "user"
  password = "password"
}
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { TestAccPreCheck(t) },
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Steps: []resource.TestStep{
					{Config: other},
					{
						Config:       other + fmt.Sprintf("\nresource %q \"imported\" {%s\n}\n", resourceType, attributes),
						ResourceName: resourceType + ".imported",
						ImportState:  true,
						ImportStateIdFunc: func(s *terraform.State) (string, error) {
							return s.RootModule().Resources["octopusdeploy_username_password_account.other"].Primary.ID, nil
						},
						ExpectError: regexp.MustCompile(`is a UsernamePassword account`),
					},
				},
			})
		})
	}
}
