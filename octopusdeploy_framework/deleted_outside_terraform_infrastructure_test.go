package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Deployment targets, workers and worker pools deleted outside Terraform.

func deletedOutsideInfrastructureConfig(space *TestSpace, resourceType string, attributes string) string {
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "%[1]s"
}

resource "octopusdeploy_machine_policy" "test" {
  name = "%[2]s"
}

resource "octopusdeploy_static_worker_pool" "test" {
  name = "%[3]s"
}

resource "octopusdeploy_ssh_key_account" "test" {
  name             = "%[4]s"
  username         = "user"
  private_key_file = "private-key"
}

resource "octopusdeploy_azure_service_principal" "test" {
  name            = "%[5]s"
  application_id  = "00000000-0000-0000-0000-000000000001"
  subscription_id = "00000000-0000-0000-0000-000000000002"
  tenant_id       = "00000000-0000-0000-0000-000000000003"
  password        = "password"
}

resource "octopusdeploy_azure_subscription_account" "test" {
  name            = "%[6]s"
  subscription_id = "00000000-0000-0000-0000-000000000002"
}

resource "octopusdeploy_username_password_account" "test" {
  name     = "%[7]s"
  username = "user"
  password = "password"
}

resource "octopusdeploy_%[8]s" "test" {
  name = "%[9]s"
%[10]s
}
`, deletedOutsideName(), deletedOutsideName(), deletedOutsideName(), deletedOutsideName(), deletedOutsideName(),
		deletedOutsideName(), deletedOutsideName(), resourceType, deletedOutsideName(), attributes)
}

type deletedOutsideInfrastructureCase struct {
	resourceType string
	collection   string
	attributes   string
}

func testDeletedOutsideTerraformInfrastructure(t *testing.T, cases []deletedOutsideInfrastructureCase) {
	for _, c := range cases {
		t.Run(c.resourceType, func(t *testing.T) {
			space := NewTestSpace(t)
			address := "octopusdeploy_" + c.resourceType + ".test"
			testDeletedOutsideTerraform(t, deletedOutsideInfrastructureConfig(space, c.resourceType, c.attributes), address, deleteFromSpace(space.ID, address, c.collection))
		})
	}
}

const deletedOutsideTargetAttributes = `  environments = [octopusdeploy_environment.test.id]
  roles        = ["role"]
`

func TestAccDeletedOutsideTerraformDeploymentTargets(t *testing.T) {
	testDeletedOutsideTerraformInfrastructure(t, []deletedOutsideInfrastructureCase{
		{"azure_service_fabric_cluster_deployment_target", "machines", deletedOutsideTargetAttributes + `  connection_endpoint = "https://fabric.example.com:19000"`},
		{"azure_web_app_deployment_target", "machines", deletedOutsideTargetAttributes + `  account_id          = octopusdeploy_azure_service_principal.test.id
  resource_group_name = "group"
  web_app_name        = "app"`},
		{"cloud_region_deployment_target", "machines", deletedOutsideTargetAttributes},
		{"kubernetes_agent_deployment_target", "machines", deletedOutsideTargetAttributes + `  uri        = "poll://abcdef0123456789/"
  thumbprint = "1234567890ABCDEF1234567890ABCDEF12345678"`},
		{"kubernetes_cluster_deployment_target", "machines", deletedOutsideTargetAttributes + `  cluster_url           = "https://k8s.example.com"
  skip_tls_verification = true
  authentication {
    account_id = octopusdeploy_username_password_account.test.id
  }`},
		{"listening_tentacle_deployment_target", "machines", deletedOutsideTargetAttributes + `  tentacle_url = "https://tentacle.example.com:10933/"
  thumbprint   = "1234567890ABCDEF1234567890ABCDEF12345678"`},
		{"offline_package_drop_deployment_target", "machines", deletedOutsideTargetAttributes + `  applications_directory = "C:\\Applications"
  working_directory      = "C:\\Octopus"
  sensitive_variables_encryption_password = "password"`},
		{"polling_tentacle_deployment_target", "machines", deletedOutsideTargetAttributes + `  tentacle_url = "poll://fedcba9876543210/"
  thumbprint   = "1234567890ABCDEF1234567890ABCDEF12345678"`},
		{"ssh_connection_deployment_target", "machines", deletedOutsideTargetAttributes + `  account_id  = octopusdeploy_ssh_key_account.test.id
  host        = "ssh.example.com"
  fingerprint = "SHA256:abcdef"`},
	})
}

func TestAccDeletedOutsideTerraformWorkers(t *testing.T) {
	testDeletedOutsideTerraformInfrastructure(t, []deletedOutsideInfrastructureCase{
		{"kubernetes_agent_worker", "workers", `  worker_pool_ids = [octopusdeploy_static_worker_pool.test.id]
  uri             = "poll://abcdef0123456789/"
  thumbprint      = "1234567890ABCDEF1234567890ABCDEF12345678"`},
		{"listening_tentacle_worker", "workers", `  worker_pool_ids   = [octopusdeploy_static_worker_pool.test.id]
  machine_policy_id = octopusdeploy_machine_policy.test.id
  uri               = "https://tentacle.example.com:10933/"
  thumbprint        = "1234567890ABCDEF1234567890ABCDEF12345678"`},
		{"ssh_connection_worker", "workers", `  worker_pool_ids   = [octopusdeploy_static_worker_pool.test.id]
  machine_policy_id = octopusdeploy_machine_policy.test.id
  account_id        = octopusdeploy_ssh_key_account.test.id
  host              = "ssh.example.com"
  port              = 22
  fingerprint       = "SHA256:abcdef"
  dotnet_platform   = "linux-x64"`},
	})
}

// The test server cannot create these, so they go through the API stub.
func TestAccDeletedOutsideTerraformStubbedInfrastructure(t *testing.T) {
	cases := []deletedOutsideInfrastructureCase{
		{"azure_cloud_service_deployment_target", "machines", deletedOutsideTargetAttributes + `  account_id           = octopusdeploy_azure_subscription_account.test.id
  cloud_service_name   = "cloud-service"
  storage_account_name = "storage-account"`},
		{"dynamic_worker_pool", "workerpools", `  worker_type = "WindowsDefault"`},
	}
	for _, c := range cases {
		t.Run(c.resourceType, func(t *testing.T) {
			space := NewTestSpace(t)
			useOctopusAPIStub(t)
			address := "octopusdeploy_" + c.resourceType + ".test"
			testDeletedOutsideTerraform(t, deletedOutsideInfrastructureConfig(space, c.resourceType, c.attributes), address, deleteFromSpace(space.ID, address, c.collection))
		})
	}
}

func TestAccDeletedOutsideTerraformParentEnvironment(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_parent_environment" "test" {
  name     = "%s"
  space_id = "%s"
  automatic_deprovisioning_rule = {
    days  = 7
    hours = 0
  }
}
`, deletedOutsideName(), space.ID)
	testDeletedOutsideTerraform(t, config, "octopusdeploy_parent_environment.test", func(s *terraform.State) error {
		attributes, err := stateAttributes(s, "octopusdeploy_parent_environment.test")
		if err != nil {
			return err
		}
		return deleteAPIPath(fmt.Sprintf("/api/spaces/%s/parentEnvironments/%s", space.ID, attributes["id"]))
	})
}
