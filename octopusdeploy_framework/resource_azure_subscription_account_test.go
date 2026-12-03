package octopusdeploy_framework

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"software.sslmate.com/src/go-pkcs12"
)

func TestAccOctopusDeployAzureSubscriptionAccountBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_subscription_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	subscriptionID := uuid.New()
	azureEnvironment := "AzureChinaCloud"

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureSubscriptionAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureSubscriptionAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "subscription_id", subscriptionID.String()),
					resource.TestCheckResourceAttr(prefix, "azure_environment", azureEnvironment),
					resource.TestCheckResourceAttr(prefix, "management_endpoint", "https://management.core.chinacloudapi.cn/"),
					resource.TestCheckResourceAttr(prefix, "storage_endpoint_suffix", "core.chinacloudapi.cn"),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", string(core.TenantedDeploymentModeUntenanted)),
					resource.TestCheckResourceAttrSet(prefix, "id"),
				),
				Config: testAccAzureSubscriptionAccountBasic(localName, name, description, subscriptionID, azureEnvironment, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAzureSubscriptionAccountUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_subscription_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	subscriptionID := uuid.New()
	azureEnvironment := "AzureChinaCloud"

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureSubscriptionAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureSubscriptionAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "subscription_id", subscriptionID.String()),
				),
				Config: testAccAzureSubscriptionAccountBasic(localName, name, description, subscriptionID, azureEnvironment, space.ID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureSubscriptionAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
					resource.TestCheckResourceAttr(prefix, "subscription_id", subscriptionID.String()),
				),
				Config: testAccAzureSubscriptionAccountBasic(localName, newName, newDescription, subscriptionID, azureEnvironment, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAzureSubscriptionAccountMinimal(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_subscription_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	subscriptionID := uuid.New()

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureSubscriptionAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureSubscriptionAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "subscription_id", subscriptionID.String()),
					resource.TestCheckResourceAttrSet(prefix, "id"),
				),
				Config: testAccAzureSubscriptionAccountMinimal(localName, name, subscriptionID, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAzureSubscriptionAccountTenanted(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_subscription_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	subscriptionID := uuid.New()

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureSubscriptionAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAzureSubscriptionAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "subscription_id", subscriptionID.String()),
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", string(core.TenantedDeploymentModeTenantedOrUntenanted)),
				),
				Config: testAccAzureSubscriptionAccountTenanted(localName, name, subscriptionID, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAzureSubscriptionAccountImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_azure_subscription_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	subscriptionID := uuid.New()
	azureEnvironment := "AzureChinaCloud"

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureSubscriptionAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAzureSubscriptionAccountBasic(localName, name, description, subscriptionID, azureEnvironment, space.ID),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"certificate", "certificate_thumbprint"},
				ImportStateIdFunc:       testAccAzureSubscriptionAccountImportStateIdFunc(resourceName),
			},
		},
	})
}

func TestAccOctopusDeployAzureSubscriptionAccountCertificate(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_azure_subscription_account." + localName
	subscriptionID := uuid.New()
	firstCertificate := generateTestPfxData(t, "first.example.com")
	secondCertificate := generateTestPfxData(t, "second.example.com")

	config := func(certificate string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`resource "octopusdeploy_azure_subscription_account" "%s" {
			name            = "Management Certificate"
			subscription_id = "%s"
			certificate     = "%s"
		}`, localName, subscriptionID, certificate)
	}
	var firstThumbprint string
	thumbprintOnServer := func(changedFrom *string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			account, err := accounts.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			subscription, ok := account.(*accounts.AzureSubscriptionAccount)
			if !ok {
				return fmt.Errorf("account is a %T", account)
			}
			if subscription.CertificateThumbprint == "" {
				return fmt.Errorf("the server has no certificate thumbprint")
			}
			if changedFrom == nil {
				firstThumbprint = subscription.CertificateThumbprint
			} else if subscription.CertificateThumbprint == *changedFrom {
				return fmt.Errorf("the certificate thumbprint did not change")
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAzureSubscriptionAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(firstCertificate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "certificate", firstCertificate),
					thumbprintOnServer(nil),
				),
			},
			{
				Config: config(secondCertificate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "certificate", secondCertificate),
					thumbprintOnServer(&firstThumbprint),
				),
			},
		},
	})
}

// generateTestPfxData returns a base64 encoded, passwordless PFX holding a self-signed certificate and its key.
func generateTestPfxData(t *testing.T, commonName string) string {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pfx, err := pkcs12.Passwordless.Encode(key, certificate, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(pfx)
}

func testAccAzureSubscriptionAccountBasic(localName, name, description string, subscriptionID uuid.UUID, azureEnvironment, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_azure_subscription_account" "%s" {
		name                    = "%s"
		description             = "%s"
		subscription_id         = "%s"
		azure_environment       = "%s"
		management_endpoint     = "https://management.core.chinacloudapi.cn/"
		storage_endpoint_suffix = "core.chinacloudapi.cn"
		space_id                = "%s"
	}`, localName, name, description, subscriptionID.String(), azureEnvironment, spaceID)
}

func testAccAzureSubscriptionAccountMinimal(localName, name string, subscriptionID uuid.UUID, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_azure_subscription_account" "%s" {
		name            = "%s"
		subscription_id = "%s"
		space_id        = "%s"
	}`, localName, name, subscriptionID.String(), spaceID)
}

func testAccAzureSubscriptionAccountTenanted(localName, name string, subscriptionID uuid.UUID, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_azure_subscription_account" "%s" {
		name                              = "%s"
		subscription_id                   = "%s"
		space_id                          = "%s"
		tenanted_deployment_participation = "%s"
	}`, localName, name, subscriptionID.String(), spaceID, string(core.TenantedDeploymentModeTenantedOrUntenanted))
}

func testAccAzureSubscriptionAccountExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		accountID := rs.Primary.ID
		if _, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], accountID); err != nil {
			return err
		}

		return nil
	}
}

func testAccAzureSubscriptionAccountCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_azure_subscription_account" {
			continue
		}

		if account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil {
			return fmt.Errorf("Azure Subscription account (%s) still exists", account.GetID())
		}
	}

	return nil
}

func testAccAzureSubscriptionAccountImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}
