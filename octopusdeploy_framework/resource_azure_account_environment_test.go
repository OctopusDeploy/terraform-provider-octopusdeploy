package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Covers azure_environment with the matching endpoints on the Azure service principal and OpenID Connect
// accounts. The provider keeps azure_environment in state but has never sent it to the API (see
// flattenAccountAzureEnvironment), so only the endpoints are checked on the server.

func TestAccOctopusDeployAzureServicePrincipalAccountEnvironment(t *testing.T) {
	testAccAzureAccountEnvironment(t, "octopusdeploy_azure_service_principal", `password = "secret"`, []string{"password"})
}

func TestAccOctopusDeployAzureOpenIDConnectAccountEnvironment(t *testing.T) {
	// Without audience a refresh reports the server default (kept from the SDK, see flattenAppliedAzureOpenIDConnectAccount).
	testAccAzureAccountEnvironment(t, "octopusdeploy_azure_openid_connect", `
				execution_subject_keys = ["space"]
				audience               = "api://AzureADTokenExchange"`, nil)
}

func testAccAzureAccountEnvironment(t *testing.T, resourceType string, extra string, importIgnore []string) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := resourceType + "." + localName
	applicationID, tenantID, subscriptionID := uuid.New(), uuid.New(), uuid.New()

	config := func(environment string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "%s" "%s" {
				name            = "Azure Environment"
				application_id  = "%s"
				tenant_id       = "%s"
				subscription_id = "%s"
				%s
				%s
			}`, resourceType, localName, applicationID, tenantID, subscriptionID, extra, environment)
	}
	environment := func(name, authentication, resourceManager string) string {
		return fmt.Sprintf(`
				azure_environment         = "%s"
				authentication_endpoint   = "%s"
				resource_manager_endpoint = "%s"`, name, authentication, resourceManager)
	}
	checks := func(name, authentication, resourceManager string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(prefix, "azure_environment", name),
			resource.TestCheckResourceAttr(prefix, "authentication_endpoint", authentication),
			resource.TestCheckResourceAttr(prefix, "resource_manager_endpoint", resourceManager),
			func(s *terraform.State) error {
				account, err := accounts.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
				if err != nil {
					return err
				}
				var got [2]string
				switch a := account.(type) {
				case *accounts.AzureServicePrincipalAccount:
					got = [2]string{a.AuthenticationEndpoint, a.ResourceManagerEndpoint}
				case *accounts.AzureOIDCAccount:
					got = [2]string{a.AuthenticationEndpoint, a.ResourceManagerEndpoint}
				default:
					return fmt.Errorf("unexpected account type %T", account)
				}
				if want := [2]string{authentication, resourceManager}; got != want {
					return fmt.Errorf("endpoints on the server = %v, want %v", got, want)
				}
				return nil
			},
		)
	}

	china := []string{"AzureChinaCloud", "https://login.chinacloudapi.cn/", "https://management.chinacloudapi.cn/"}
	usGov := []string{"AzureUSGovernment", "https://login.microsoftonline.us/", "https://management.usgovcloudapi.net/"}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config(environment(china[0], china[1], china[2])), Check: checks(china[0], china[1], china[2])},
			{Config: config(environment(usGov[0], usGov[1], usGov[2])), Check: checks(usGov[0], usGov[1], usGov[2])},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
				// azure_environment is not stored on the server, so an import cannot restore it.
				ImportStateVerifyIgnore: append([]string{"azure_environment"}, importIgnore...),
			},
			{Config: config(`azure_environment = "AzureCloud"`), Check: checks("AzureCloud", "", "")},
		},
	})
}
