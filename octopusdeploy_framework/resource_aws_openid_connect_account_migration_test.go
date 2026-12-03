package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Release 1.22.1 sets the API's string session_duration on an int attribute. That d.Set fails, which panics only with
// TF_ACC set, so these tests unset TF_ACC for the 1.22.1 steps. 1.22.1 therefore keeps session_duration from the
// configuration, or null when unset.
//
// With session_duration unset, this build stores the server's default. 1.22.1 never reads session_duration, so after a
// rollback it plans one update of session_duration to null; once applied, its plans are empty again.
func awsOpenIDConnectAccountRollbackPlanChecks() []plancheck.PlanCheck {
	address := "octopusdeploy_aws_openid_connect_account.account"
	return []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
		plancheck.ExpectKnownValue(address, tfjsonpath.New("session_duration"), knownvalue.Null()),
	}
}

func TestAwsOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	prefix := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	testAccountMigrationWithoutTFAcc(t, "octopusdeploy_aws_openid_connect_account", func(name string) string {
		return accountMigrationScopeConfig(space.ID, prefix) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "account" {
  name                              = "%s"
  description                       = "AWS OIDC account migration test"
  space_id                          = "%s"
  role_arn                          = "arn:aws:iam::123456789012:role/migration-test"
  region                            = "ap-southeast-2"
  session_duration                  = 7200
  execution_subject_keys            = ["space", "project"]
  health_subject_keys               = ["target"]
  account_test_subject_keys         = ["type"]
  custom_claims = {
    claim1 = "value1"
  }
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID)
	})
}

func TestAwsOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigrationWithoutTFAcc(t, "octopusdeploy_aws_openid_connect_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "account" {
  name     = "%s"
  role_arn = "arn:aws:iam::123456789012:role/migration-test"
}`, name)
	}, awsOpenIDConnectAccountRollbackPlanChecks()...)
}

// session_duration = 0 is not sent, so the server stores its default. Both 1.22.1 and this build keep 0 in state.
func TestAwsOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_ZeroSessionDuration(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigrationWithoutTFAcc(t, "octopusdeploy_aws_openid_connect_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "account" {
  name             = "%s"
  role_arn         = "arn:aws:iam::123456789012:role/migration-test"
  session_duration = 0
}`, name)
	})
}

// custom_claims = {} is left out: 1.22.1 stores it as null, so this build plans a one-time update from null to {}.
func TestAwsOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigrationWithoutTFAcc(t, "octopusdeploy_aws_openid_connect_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "account" {
  name                      = "%s"
  role_arn                  = "arn:aws:iam::123456789012:role/migration-test"
  description               = ""
  region                    = ""
  execution_subject_keys    = []
  health_subject_keys       = []
  account_test_subject_keys = []
  environments              = []
  tenants                   = []
  tenant_tags               = []
}`, name)
	}, awsOpenIDConnectAccountRollbackPlanChecks()...)
}
