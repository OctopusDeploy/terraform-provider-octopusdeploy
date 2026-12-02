package octopusdeploy

import (
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	uuid "github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func testAccountExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		accountID := s.RootModule().Resources[prefix].Primary.ID
		if _, err := octoClient.Accounts.GetByID(accountID); err != nil {
			return err
		}

		return nil
	}
}

func testAccountCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_account" {
			continue
		}

		account, err := octoClient.Accounts.GetByID(rs.Primary.ID)
		if err == nil && account != nil {
			return fmt.Errorf("account (%s) still exists", rs.Primary.ID)
		}
	}

	return nil
}

func testGcpAccount(localName string, name string, jsonKey string) string {
	return fmt.Sprintf(`resource "octopusdeploy_gcp_account" "%s" {
		json_key = "%s"
		name = "%s"
	}`, localName, jsonKey, name)
}

func testAzureServicePrincipalAccountBasic(localName string, name string, description string, applicationID uuid.UUID, tenantID uuid.UUID, subscriptionID uuid.UUID, password string, tenantedDeploymentParticipation core.TenantedDeploymentMode) string {
	return fmt.Sprintf(`resource "octopusdeploy_azure_service_principal" "%s" {
		application_id = "%s"
		description = "%s"
		name = "%s"
		password = "%s"
		subscription_id = "%s"
		tenant_id = "%s"
		tenanted_deployment_participation = "%s"
	}

	data "octopusdeploy_accounts" "test" {
		ids = [octopusdeploy_azure_service_principal.%s.id]
	}`, localName, applicationID, description, name, password, subscriptionID, tenantID, tenantedDeploymentParticipation, localName)
}
