package octopusdeploy_framework

import (
	"fmt"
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
