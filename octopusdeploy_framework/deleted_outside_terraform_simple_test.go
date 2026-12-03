package octopusdeploy_framework

import (
	"fmt"
	"testing"
)

// Feeds, accounts and other standalone objects deleted outside Terraform with
// DELETE /api/{space_id}/{collection}/{id}, or DELETE /api/{collection}/{id} when global is set.

type deletedOutsideSimpleCase struct {
	resourceType string
	collection   string
	attributes   string
	global       bool
}

func testDeletedOutsideTerraformSimple(t *testing.T, cases []deletedOutsideSimpleCase) {
	for _, c := range cases {
		t.Run(c.resourceType, func(t *testing.T) {
			space := NewTestSpace(t)
			address := "octopusdeploy_" + c.resourceType + ".test"
			config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_%s" "test" {
  name = "%s"
%s
}
`, c.resourceType, deletedOutsideName(), c.attributes)
			deleteFn := deleteFromSpace(space.ID, address, c.collection)
			if c.global {
				deleteFn = deleteGlobal(address, c.collection)
			}
			testDeletedOutsideTerraform(t, config, address, deleteFn)
		})
	}
}

func TestAccDeletedOutsideTerraformFeeds(t *testing.T) {
	testDeletedOutsideTerraformSimple(t, []deletedOutsideSimpleCase{
		{"artifactory_generic_feed", "feeds", `feed_uri = "https://example.jfrog.io"
  repository = "repo"`, false},
		{"aws_elastic_container_registry", "feeds", `region = "us-east-1"
  access_key = "access"
  secret_key = "secret"`, false},
		{"azure_container_registry", "feeds", `feed_uri = "https://test.azurecr.io"`, false},
		{"docker_container_registry", "feeds", `feed_uri = "https://index.docker.io"`, false},
		{"gcs_storage_feed", "feeds", `project = "project"
  use_service_account_key = true
  service_account_json_key = "key"`, false},
		{"github_repository_feed", "feeds", `feed_uri = "https://api.github.com"`, false},
		{"google_container_registry", "feeds", `feed_uri = "https://gcr.io/test-project"`, false},
		{"helm_feed", "feeds", `feed_uri = "https://charts.helm.sh/stable"`, false},
		{"maven_feed", "feeds", `feed_uri = "https://repo.maven.apache.org/maven2/"`, false},
		{"npm_feed", "feeds", `feed_uri = "https://registry.npmjs.org"`, false},
		{"nuget_feed", "feeds", `feed_uri = "https://api.nuget.org/v3/index.json"`, false},
		{"oci_registry_feed", "feeds", `feed_uri = "oci://registry-1.docker.io"`, false},
		{"pypi_feed", "feeds", `feed_uri = "https://pypi.org"`, false},
		{"s3_feed", "feeds", `use_machine_credentials = false
  access_key = "access"
  secret_key = "secret"`, false},
	})
}

func TestAccDeletedOutsideTerraformAccounts(t *testing.T) {
	testDeletedOutsideTerraformSimple(t, []deletedOutsideSimpleCase{
		{"aws_account", "accounts", `access_key = "access"
  secret_key = "secret"`, false},
		{"aws_openid_connect_account", "accounts", `role_arn = "arn:aws:iam::123456789012:role/test"`, false},
		{"azure_openid_connect", "accounts", `application_id = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id = "00000000-0000-0000-0000-000000000003"
  audience = "api://AzureADTokenExchange"`, false},
		{"azure_service_principal", "accounts", `application_id = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id = "00000000-0000-0000-0000-000000000003"
  password = "password"`, false},
		{"azure_subscription_account", "accounts", `subscription_id = "00000000-0000-0000-0000-000000000002"`, false},
		{"gcp_account", "accounts", `json_key = "{\"type\":\"service_account\"}"`, false},
		{"generic_oidc_account", "accounts", `audience = "api://default"
  execution_subject_keys = ["space"]`, false},
		{"ssh_key_account", "accounts", `username = "user"
  private_key_file = "private-key"`, false},
		{"token_account", "accounts", `token = "token"`, false},
		{"username_password_account", "accounts", `username = "user"
  password = "password"`, false},
	})
}

func TestAccDeletedOutsideTerraformSpaceObjects(t *testing.T) {
	testDeletedOutsideTerraformSimple(t, []deletedOutsideSimpleCase{
		{"certificate", "certificates", fmt.Sprintf(`certificate_data = "%s"
  password = "unused"`, testCertificateData), false},
		{"git_credential", "git-credentials", `username = "user"
  password = "password"`, false},
		{"library_variable_set", "libraryvariablesets", ``, false},
		{"machine_policy", "machinepolicies", ``, false},
		{"machine_proxy", "proxies", `host = "proxy.example.com"
  port = 3128
  username = "user"
  password = "password"`, false},
		{"script_module", "libraryvariablesets", `script {
    body   = "echo hello"
    syntax = "PowerShell"
  }`, false},
		{"step_template", "actiontemplates", `action_type = "Octopus.Script"
  step_package_id = "Octopus.Script"
  packages = []
  parameters = []
  properties = {
    "Octopus.Action.Script.ScriptBody"   = "echo hello"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
  }`, false},
		{"subscription", "subscriptions", `event_notification_subscription = {
    webhook_uri     = "https://example.com/hook"
    webhook_timeout = "00:00:10"
    filter = {
      event_categories = ["Modified"]
    }
  }`, false},
		{"static_worker_pool", "workerpools", ``, false},
		{"tag_set", "tagsets", ``, false},
	})
}

func TestAccDeletedOutsideTerraformGlobalObjects(t *testing.T) {
	testDeletedOutsideTerraformSimple(t, []deletedOutsideSimpleCase{
		{"team", "teams", ``, true},
		{"user_role", "userroles", ``, true},
	})
}

func TestAccDeletedOutsideTerraformPlatformHub(t *testing.T) {
	testDeletedOutsideTerraformSimple(t, []deletedOutsideSimpleCase{
		{"platform_hub_aws_account", "platformhub/accounts", `access_key = "access"
  secret_key = "secret"`, true},
		{"platform_hub_aws_openid_connect_account", "platformhub/accounts", `role_arn = "arn:aws:iam::123456789012:role/test"`, true},
		{"platform_hub_azure_oidc_account", "platformhub/accounts", `application_id = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id = "00000000-0000-0000-0000-000000000003"`, true},
		{"platform_hub_azure_service_principal_account", "platformhub/accounts", `application_id = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id = "00000000-0000-0000-0000-000000000003"
  password = "password"`, true},
		{"platform_hub_gcp_account", "platformhub/accounts", `json_key = "{\"type\":\"service_account\"}"`, true},
		{"platform_hub_generic_oidc_account", "platformhub/accounts", `audience = "api://default"`, true},
		{"platform_hub_git_credential", "platformhub/git-credentials", `username = "user"
  password = "password"`, true},
		{"platform_hub_username_password_account", "platformhub/accounts", `username = "user"
  password = "password"`, true},
	})
}
