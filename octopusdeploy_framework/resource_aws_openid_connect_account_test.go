package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployAWSOpenIDConnectAccountBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_aws_openid_connect_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	roleArn := "arn:aws:iam::123456789012:role/test-role"
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAWSOpenIDConnectAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAWSOpenIDConnectAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "role_arn", roleArn),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", string(core.TenantedDeploymentModeUntenanted)),
					resource.TestCheckResourceAttrSet(prefix, "id"),
					// Skip checking session_duration as SDK returns string but expects int
				),
				Config: testAccAWSOpenIDConnectAccountBasic(localName, name, description, roleArn, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAWSOpenIDConnectAccountUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_aws_openid_connect_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	roleArn := "arn:aws:iam::123456789012:role/test-role"
	newRoleArn := "arn:aws:iam::123456789012:role/updated-test-role"
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAWSOpenIDConnectAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAWSOpenIDConnectAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "role_arn", roleArn),
				),
				Config: testAccAWSOpenIDConnectAccountBasic(localName, name, description, roleArn, space.ID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAWSOpenIDConnectAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
					resource.TestCheckResourceAttr(prefix, "role_arn", newRoleArn),
				),
				Config: testAccAWSOpenIDConnectAccountBasic(localName, newName, newDescription, newRoleArn, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAWSOpenIDConnectAccountWithSubjectKeys(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_aws_openid_connect_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	roleArn := "arn:aws:iam::123456789012:role/test-role"
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAWSOpenIDConnectAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccAWSOpenIDConnectAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "execution_subject_keys.#", "1"),
					resource.TestCheckResourceAttr(prefix, "execution_subject_keys.0", "space"),
					resource.TestCheckResourceAttr(prefix, "health_subject_keys.#", "1"),
					resource.TestCheckResourceAttr(prefix, "health_subject_keys.0", "target"),
					resource.TestCheckResourceAttr(prefix, "account_test_subject_keys.#", "1"),
					resource.TestCheckResourceAttr(prefix, "account_test_subject_keys.0", "type"),
				),
				Config: testAccAWSOpenIDConnectAccountWithSubjectKeys(localName, name, description, roleArn, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployAWSOpenIDConnectAccountImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_aws_openid_connect_account." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	roleArn := "arn:aws:iam::123456789012:role/test-role"
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAWSOpenIDConnectAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAWSOpenIDConnectAccountBasic(localName, name, description, roleArn, space.ID),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"session_duration"},
				ImportStateIdFunc:       testAccAWSOpenIDConnectAccountImportStateIdFunc(resourceName),
			},
		},
	})
}

func testAccAWSOpenIDConnectAccountBasic(localName, name, description, roleArn, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_aws_openid_connect_account" "%s" {
		name         = "%s"
		description  = "%s"
		role_arn     = "%s"
		space_id     = "%s"
	}`, localName, name, description, roleArn, spaceID)
}

func testAccAWSOpenIDConnectAccountWithSubjectKeys(localName, name, description, roleArn, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_aws_openid_connect_account" "%s" {
		name                     = "%s"
		description              = "%s"
		role_arn                 = "%s"
		space_id                 = "%s"
		execution_subject_keys   = ["space"]
		health_subject_keys      = ["target"]
		account_test_subject_keys = ["type"]
	}`, localName, name, description, roleArn, spaceID)
}

func testAccAWSOpenIDConnectAccountExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		accountID := rs.Primary.ID
		if _, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], accountID); err != nil {
			return err
		}

		return nil
	}
}

func testAccAWSOpenIDConnectAccountCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_aws_openid_connect_account" {
			continue
		}

		if account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil {
			return fmt.Errorf("AWS OIDC account (%s) still exists", account.GetID())
		}
	}

	return nil
}

func testAccAWSOpenIDConnectAccountImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}

// Covers every attribute, since the migration test for this resource cannot run against release 1.22.1. Moved from
// the SDK test, which checked session_duration and custom claims holding JSON.
func TestAccOctopusDeployAWSOpenIDConnectAccountAllAttributes(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_aws_openid_connect_account." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	config := func(customClaims string) string {
		return accountMigrationScopeConfig(space.ID, name) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "%s" {
  name                              = "%s"
  description                       = "AWS OIDC account with every attribute"
  space_id                          = "%s"
  role_arn                          = "arn:aws:iam::123456789012:role/test-role"
  region                            = "ap-southeast-2"
  session_duration                  = 3600
  execution_subject_keys            = ["space"]
  health_subject_keys               = ["target"]
  account_test_subject_keys         = ["type"]
  custom_claims                     = %s
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, localName, name, space.ID, customClaims)
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAWSOpenIDConnectAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`{ claim1 = "value1" }`),
				Check: resource.ComposeTestCheckFunc(
					testAccAWSOpenIDConnectAccountExists(prefix),
					resource.TestCheckResourceAttr(prefix, "region", "ap-southeast-2"),
					resource.TestCheckResourceAttr(prefix, "session_duration", "3600"),
					resource.TestCheckResourceAttr(prefix, "tenanted_deployment_participation", string(core.TenantedDeploymentModeTenantedOrUntenanted)),
					resource.TestCheckResourceAttr(prefix, "environments.#", "2"),
					resource.TestCheckResourceAttr(prefix, "tenants.#", "1"),
					resource.TestCheckResourceAttr(prefix, "tenant_tags.0", name+"-tags/tag"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.%", "1"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.claim1", "value1"),
				),
			},
			{
				Config: config(`{
    claim1 = "value1"
    claim2 = "{\"nestedClaim1\":\"value2\",\"nestedClaim2\":\"value3\"}"
    claim3 = "[\"value4\",\"value5\",\"value6\"]"
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "custom_claims.claim1", "value1"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.claim2", "{\"nestedClaim1\":\"value2\",\"nestedClaim2\":\"value3\"}"),
					resource.TestCheckResourceAttr(prefix, "custom_claims.claim3", "[\"value4\",\"value5\",\"value6\"]"),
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

// session_duration = 0 is not sent, so the server stores its default. As in 1.22.1, state keeps the configured 0, and
// removing the attribute keeps the current value.
func TestAccOctopusDeployAWSOpenIDConnectAccountZeroSessionDuration(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_aws_openid_connect_account." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	config := func(sessionDuration string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "%s" {
  name     = "%s"
  space_id = "%s"
  role_arn = "arn:aws:iam::123456789012:role/test-role"
  %s
}`, localName, name, space.ID, sessionDuration)
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccAWSOpenIDConnectAccountCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config("session_duration = 0"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "session_duration", "0"),
					testAccAWSOpenIDConnectAccountServerSessionDuration(prefix, "3600"),
				),
			},
			{
				Config: config("session_duration = 7200"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "session_duration", "7200"),
					testAccAWSOpenIDConnectAccountServerSessionDuration(prefix, "7200"),
				),
			},
			{
				Config: config("session_duration = 0"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "session_duration", "0"),
					testAccAWSOpenIDConnectAccountServerSessionDuration(prefix, "3600"),
				),
			},
			{
				Config:   config(""),
				PlanOnly: true,
			},
		},
	})
}

func testAccAWSOpenIDConnectAccountServerSessionDuration(prefix string, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID)
		if err != nil {
			return err
		}
		if actual := account.(*accounts.AwsOIDCAccount).SessionDuration; actual != expected {
			return fmt.Errorf("expected the server's session duration to be %q, got %q", expected, actual)
		}
		return nil
	}
}
