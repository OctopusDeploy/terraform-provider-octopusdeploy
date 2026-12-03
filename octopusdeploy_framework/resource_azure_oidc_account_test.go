package octopusdeploy_framework

import (
	"fmt"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployAzureOIDCAccountBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_openid_connect." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	applicationID := uuid.New()
	tenantID := uuid.New()
	subscriptionID := uuid.New()

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureOIDCAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureOIDCAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "application_id", applicationID.String()),
					resource.TestCheckResourceAttr(prefix, "tenant_id", tenantID.String()),
					resource.TestCheckResourceAttr(prefix, "subscription_id", subscriptionID.String()),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttr(prefix, "audience", "api://AzureADTokenExchange"),
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", string(core.TenantedDeploymentModeUntenanted)),
					resource.TestCheckResourceAttrSet(prefix, "id"),
				),
				Config: testAccAzureOIDCAccountBasic(space.ID, localName, name, description, applicationID, tenantID, subscriptionID),
			},
		},
	})
}

func TestAccOctopusDeployAzureOIDCAccountUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_openid_connect." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	applicationID := uuid.New()
	tenantID := uuid.New()
	subscriptionID := uuid.New()

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureOIDCAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureOIDCAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "application_id", applicationID.String()),
				),
				Config: testAccAzureOIDCAccountBasic(space.ID, localName, name, description, applicationID, tenantID, subscriptionID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureOIDCAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
					resource.TestCheckResourceAttr(prefix, "application_id", applicationID.String()),
				),
				Config: testAccAzureOIDCAccountBasic(space.ID, localName, newName, newDescription, applicationID, tenantID, subscriptionID),
			},
		},
	})
}

func TestAccOctopusDeployAzureOIDCAccountWithSubjectKeys(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_openid_connect." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	applicationID := uuid.New()
	tenantID := uuid.New()
	subscriptionID := uuid.New()

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureOIDCAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureOIDCAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "execution_subject_keys.#", "1"),
					resource.TestCheckResourceAttr(prefix, "execution_subject_keys.0", "space"),
					resource.TestCheckResourceAttr(prefix, "health_subject_keys.#", "1"),
					resource.TestCheckResourceAttr(prefix, "health_subject_keys.0", "target"),
					resource.TestCheckResourceAttr(prefix, "account_test_subject_keys.#", "1"),
					resource.TestCheckResourceAttr(prefix, "account_test_subject_keys.0", "type"),
				),
				Config: testAccAzureOIDCAccountWithSubjectKeys(space.ID, localName, name, description, applicationID, tenantID, subscriptionID),
			},
		},
	})
}

func TestAccOctopusDeployAzureOIDCAccountImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_azure_openid_connect." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	applicationID := uuid.New()
	tenantID := uuid.New()
	subscriptionID := uuid.New()

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureOIDCAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAzureOIDCAccountBasic(space.ID, localName, name, description, applicationID, tenantID, subscriptionID),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"audience"},
				ImportStateIdFunc:       testAccAzureOIDCAccountImportStateIdFunc(resourceName),
			},
		},
	})
}

func testAccAzureOIDCAccountBasic(spaceID, localName, name, description string, applicationID, tenantID, subscriptionID uuid.UUID) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_azure_openid_connect" "%s" {
		name            = "%s"
		description     = "%s"
		application_id  = "%s"
		tenant_id       = "%s"
		subscription_id = "%s"
		space_id        = "%s"
		audience        = "api://AzureADTokenExchange"
	}`, localName, name, description, applicationID.String(), tenantID.String(), subscriptionID.String(), spaceID)
}

func testAccAzureOIDCAccountWithSubjectKeys(spaceID, localName, name, description string, applicationID, tenantID, subscriptionID uuid.UUID) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_azure_openid_connect" "%s" {
		name                      = "%s"
		description               = "%s"
		application_id            = "%s"
		tenant_id                 = "%s"
		subscription_id           = "%s"
		space_id                  = "%s"
		audience                  = "api://AzureADTokenExchange"
		execution_subject_keys    = ["space"]
		health_subject_keys       = ["target"]
		account_test_subject_keys = ["type"]
	}`, localName, name, description, applicationID.String(), tenantID.String(), subscriptionID.String(), spaceID)
}

func testAccAzureOIDCAccountExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		accountID := rs.Primary.ID
		if _, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], accountID); err != nil {
			return err
		}

		return nil
	}
}

func testAccAzureOIDCAccountCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_azure_openid_connect" {
			continue
		}

		if account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil {
			return fmt.Errorf("Azure OIDC account (%s) still exists", account.GetID())
		}
	}

	return nil
}

func testAccAzureOIDCAccountImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}

// Regression test: a custom audience was never sent on create, so the server's default replaced it.
// The validator accepts upper case UUIDs. The configured casing must be kept, not the lower case form the client
// formats.
func TestAccOctopusDeployAzureOIDCAccountUpperCaseIDs(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_openid_connect." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tenantID := strings.ToUpper(uuid.NewString())
	space := NewTestSpace(t)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`resource "octopusdeploy_azure_openid_connect" "%s" {
		name            = "%s"
		application_id  = "%s"
		tenant_id       = "%s"
		subscription_id = "%s"
		space_id        = "%s"
		audience        = "api://AzureADTokenExchange"
	}`, localName, name, strings.ToUpper(uuid.NewString()), tenantID, strings.ToUpper(uuid.NewString()), space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureOIDCAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check:  resource.TestCheckResourceAttr(prefix, "tenant_id", tenantID),
			},
			{
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccOctopusDeployAzureOIDCAccountCustomAudience(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_openid_connect." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	audience := "api://" + acctest.RandStringFromCharSet(12, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureOIDCAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: providerSpaceConfig(space.ID) + fmt.Sprintf(`resource "octopusdeploy_azure_openid_connect" "%s" {
					name            = "%s"
					application_id  = "%s"
					tenant_id       = "%s"
					subscription_id = "%s"
					space_id        = "%s"
					audience        = "%s"
				}`, localName, name, uuid.New().String(), uuid.New().String(), uuid.New().String(), space.ID, audience),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "audience", audience),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[prefix]
						account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID)
						if err != nil {
							return err
						}
						if got := account.(*accounts.AzureOIDCAccount).Audience; got != audience {
							return fmt.Errorf("audience on the server = %q, want %q", got, audience)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccAzureOIDCAccountImportStateIdFunc(prefix),
			},
		},
	})
}
