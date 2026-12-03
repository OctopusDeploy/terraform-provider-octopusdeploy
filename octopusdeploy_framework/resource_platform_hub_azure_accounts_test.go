package octopusdeploy_framework

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubaccounts"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testAzureSubscriptionID = "11111111-1111-1111-1111-111111111111"
	testAzureTenantID       = "22222222-2222-2222-2222-222222222222"
	testAzureApplicationID  = "33333333-3333-3333-3333-333333333333"
)

func TestAccPlatformHubAzureOidcAccount(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_platform_hub_azure_oidc_account." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	updatedName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubAccountCheckDestroy("octopusdeploy_platform_hub_azure_oidc_account"),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testPlatformHubAzureOidcAccount(localName, name, "api://AzureADTokenExchange"),
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "subscription_id", testAzureSubscriptionID),
					resource.TestCheckResourceAttr(prefix, "tenant_id", testAzureTenantID),
					resource.TestCheckResourceAttr(prefix, "application_id", testAzureApplicationID),
					resource.TestCheckResourceAttr(prefix, "audience", "api://AzureADTokenExchange"),
				),
			},
			{
				Config: testPlatformHubAzureOidcAccount(localName, updatedName, "api://custom-audience"),
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", updatedName),
					resource.TestCheckResourceAttr(prefix, "audience", "api://custom-audience"),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccPlatformHubAzureServicePrincipalAccount(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_platform_hub_azure_service_principal_account." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	updatedName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubAccountCheckDestroy("octopusdeploy_platform_hub_azure_service_principal_account"),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testPlatformHubAzureServicePrincipalAccount(localName, name),
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "subscription_id", testAzureSubscriptionID),
					resource.TestCheckResourceAttr(prefix, "tenant_id", testAzureTenantID),
					resource.TestCheckResourceAttr(prefix, "application_id", testAzureApplicationID),
				),
			},
			{
				Config: testPlatformHubAzureServicePrincipalAccount(localName, updatedName),
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", updatedName),
				),
			},
			{
				ResourceName:            prefix,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func TestAccPlatformHubAzureOidcAccountEnvironmentAndSubjectKeys(t *testing.T) {
	testAccPlatformHubAzureAccountSettings(t, "octopusdeploy_platform_hub_azure_oidc_account", `audience = "api://AzureADTokenExchange"`, true)
}

func TestAccPlatformHubAzureServicePrincipalAccountEnvironment(t *testing.T) {
	testAccPlatformHubAzureAccountSettings(t, "octopusdeploy_platform_hub_azure_service_principal_account", `password = "test-password-123"`, false)
}

// testAccPlatformHubAzureAccountSettings covers description, azure_environment and the endpoints, plus the
// subject keys on the OIDC account.
func testAccPlatformHubAzureAccountSettings(t *testing.T, resourceType string, extra string, oidc bool) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := resourceType + "." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	config := func(settings string) string {
		return fmt.Sprintf(`resource "%s" "%s" {
			name            = "%s"
			subscription_id = "%s"
			tenant_id       = "%s"
			application_id  = "%s"
			%s
			%s
		}`, resourceType, localName, name, testAzureSubscriptionID, testAzureTenantID, testAzureApplicationID, extra, settings)
	}
	type values struct{ description, environment, authentication, resourceManagement string }
	settings := func(v values, subjectKeys string) string {
		s := fmt.Sprintf(`
			description                  = "%s"
			azure_environment            = "%s"
			authentication_endpoint      = "%s"
			resource_management_endpoint = "%s"`, v.description, v.environment, v.authentication, v.resourceManagement)
		if oidc {
			s += subjectKeys
		}
		return s
	}
	checks := func(v values, keys [3]string) resource.TestCheckFunc {
		checks := []resource.TestCheckFunc{
			resource.TestCheckResourceAttr(prefix, "description", v.description),
			resource.TestCheckResourceAttr(prefix, "azure_environment", v.environment),
			resource.TestCheckResourceAttr(prefix, "authentication_endpoint", v.authentication),
			resource.TestCheckResourceAttr(prefix, "resource_management_endpoint", v.resourceManagement),
			func(s *terraform.State) error {
				account, err := platformhubaccounts.GetByID(octoClient, s.RootModule().Resources[prefix].Primary.ID)
				if err != nil {
					return err
				}
				// The server sorts subject keys; the service principal account has none.
				var wantKeys, gotKeys [3]string
				for i := range keys {
					wantKeys[i] = sortedKeys(strings.Fields(strings.Trim(keys[i], "[]")))
				}
				var got values
				switch a := account.(type) {
				case *platformhubaccounts.PlatformHubAzureOidcAccount:
					got = values{a.GetDescription(), a.AzureEnvironment, a.AuthenticationEndpoint, a.ResourceManagementEndpoint}
					gotKeys = [3]string{sortedKeys(a.ExecutionSubjectKeys), sortedKeys(a.HealthSubjectKeys), sortedKeys(a.AccountTestSubjectKeys)}
				case *platformhubaccounts.PlatformHubAzureServicePrincipalAccount:
					got = values{a.GetDescription(), a.AzureEnvironment, a.AuthenticationEndpoint, a.ResourceManagementEndpoint}
					gotKeys = wantKeys
				default:
					return fmt.Errorf("unexpected account type %T", account)
				}
				if got != v || gotKeys != wantKeys {
					return fmt.Errorf("account on the server has %+v and subject keys %v, want %+v and %v", got, gotKeys, v, keys)
				}
				return nil
			},
		}
		if oidc {
			for i, attribute := range []string{"execution_subject_keys", "health_subject_keys", "account_test_subject_keys"} {
				checks = append(checks, testCheckResourceAttrSetValues(prefix, attribute, keys[i]))
			}
		}
		return resource.ComposeTestCheckFunc(checks...)
	}

	china := values{"China account", "AzureChinaCloud", "https://login.chinacloudapi.cn/", "https://management.chinacloudapi.cn/"}
	usGov := values{"US Government account", "AzureUSGovernment", "https://login.microsoftonline.us/", "https://management.usgovcloudapi.net/"}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testPlatformHubAccountCheckDestroy(resourceType),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(settings(china, `
			execution_subject_keys    = ["space", "project"]
			health_subject_keys       = ["space"]
			account_test_subject_keys = ["account"]`)),
				Check: checks(china, [3]string{"[space project]", "[space]", "[account]"}),
			},
			{
				Config: config(settings(usGov, `
			execution_subject_keys    = ["environment"]
			health_subject_keys       = ["target", "type"]
			account_test_subject_keys = ["space", "type"]`)),
				Check: checks(usGov, [3]string{"[environment]", "[target type]", "[space type]"}),
			},
			{
				ResourceName:            prefix,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func sortedKeys(keys []string) string {
	sorted := append([]string(nil), keys...)
	sort.Strings(sorted)
	return fmt.Sprint(sorted)
}

// testCheckResourceAttrSetValues checks a set attribute against a value formatted like fmt.Sprint([]string{...}),
// ignoring order.
func testCheckResourceAttrSetValues(prefix, attribute, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attributes := s.RootModule().Resources[prefix].Primary.Attributes
		var values []string
		for i := 0; ; i++ {
			value, ok := attributes[fmt.Sprintf("%s.%d", attribute, i)]
			if !ok {
				break
			}
			values = append(values, value)
		}
		if got, want := sortedKeys(values), sortedKeys(strings.Fields(strings.Trim(expected, "[]"))); got != want {
			return fmt.Errorf("%s = %s, want %s", attribute, got, want)
		}
		return nil
	}
}

func testPlatformHubAzureOidcAccount(localName, name, audience string) string {
	return fmt.Sprintf(`resource "octopusdeploy_platform_hub_azure_oidc_account" "%s" {
		name            = "%s"
		subscription_id = "%s"
		tenant_id       = "%s"
		application_id  = "%s"
		audience        = "%s"
	}`, localName, name, testAzureSubscriptionID, testAzureTenantID, testAzureApplicationID, audience)
}

func testPlatformHubAzureServicePrincipalAccount(localName, name string) string {
	return fmt.Sprintf(`resource "octopusdeploy_platform_hub_azure_service_principal_account" "%s" {
		name            = "%s"
		subscription_id = "%s"
		tenant_id       = "%s"
		application_id  = "%s"
		password        = "test-password-123"
	}`, localName, name, testAzureSubscriptionID, testAzureTenantID, testAzureApplicationID)
}

func testPlatformHubAccountExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[prefix]
		if !ok {
			return fmt.Errorf("not found: %s", prefix)
		}
		if _, err := platformhubaccounts.GetByID(octoClient, rs.Primary.ID); err != nil {
			return fmt.Errorf("error retrieving Platform Hub account %s: %s", rs.Primary.ID, err)
		}
		return nil
	}
}

func testPlatformHubAccountCheckDestroy(resourceType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}
			if account, err := platformhubaccounts.GetByID(octoClient, rs.Primary.ID); err == nil && account != nil {
				return fmt.Errorf("Platform Hub account (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
}
