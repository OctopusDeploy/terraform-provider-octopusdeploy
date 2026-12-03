package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const awsEcsClusterDeploymentTargetAddress = "octopusdeploy_aws_ecs_cluster_deployment_target.test"

// awsEcsClusterDeploymentTargetConfig returns an ECS cluster target in the test space, with an environment, a tenant,
// a machine policy, a worker pool and both AWS account types the server accepts for ECS targets.
func awsEcsClusterDeploymentTargetConfig(space *TestSpace, attributes string) string {
	random := func() string { return acctest.RandStringFromCharSet(20, acctest.CharSetAlpha) }
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "%s"
}

resource "octopusdeploy_tenant" "test" {
  name = "%s"
}

resource "octopusdeploy_machine_policy" "test" {
  name = "%s"
}

resource "octopusdeploy_static_worker_pool" "test" {
  name = "%s"
}

resource "octopusdeploy_aws_account" "test" {
  name       = "%s"
  access_key = "access-key"
  secret_key = "secret-key"
}

resource "octopusdeploy_aws_openid_connect_account" "test" {
  name     = "%s"
  role_arn = "arn:aws:iam::123456789012:role/octopus"
}

resource "octopusdeploy_aws_ecs_cluster_deployment_target" "test" {
  environments = [octopusdeploy_environment.test.id]
%s
}
`, random(), random(), random(), random(), random(), random(), attributes)
}

func TestAccOctopusDeployAwsEcsClusterDeploymentTarget(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	minimal := awsEcsClusterDeploymentTargetConfig(space, fmt.Sprintf(`
  name              = "%s"
  roles             = ["ecs"]
  cluster_name      = "my-cluster"
  region            = "us-east-1"
  use_instance_role = false
  account_id        = octopusdeploy_aws_account.test.id
`, name))
	full := awsEcsClusterDeploymentTargetConfig(space, fmt.Sprintf(`
  name                                 = "%s"
  roles                                = ["ecs", "web"]
  cluster_name                         = "other-cluster"
  region                               = "ap-southeast-2"
  use_instance_role                    = false
  account_id                           = octopusdeploy_aws_openid_connect_account.test.id
  assume_role                          = true
  assumed_role_arn                     = "arn:aws:iam::123456789012:role/deployer"
  assumed_role_session                 = "octopus"
  assume_role_session_duration_seconds = 3600
  assume_role_external_id              = "external-id"
  default_worker_pool_id               = octopusdeploy_static_worker_pool.test.id
  machine_policy_id                    = octopusdeploy_machine_policy.test.id
  is_disabled                          = true
  tenanted_deployment_participation    = "TenantedOrUntenanted"
  tenants                              = [octopusdeploy_tenant.test.id]
`, newName))
	// The worker's instance role (the default) needs no account; the ECS attributes are removed. The shared target attributes
	// (tenants, is_disabled, machine_policy_id, ...) keep their prior value when left out, as on every target type,
	// so they are reset explicitly.
	removed := awsEcsClusterDeploymentTargetConfig(space, fmt.Sprintf(`
  name                              = "%s"
  roles                             = ["ecs"]
  cluster_name                      = "other-cluster"
  region                            = "ap-southeast-2"
  is_disabled                       = false
  tenanted_deployment_participation = "Untenanted"
  tenants                           = []
`, newName))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: minimal,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(awsEcsClusterDeploymentTargetAddress, "id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "space_id", space.ID),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "name", name),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "cluster_name", "my-cluster"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "region", "us-east-1"),
					resource.TestCheckResourceAttrPair(awsEcsClusterDeploymentTargetAddress, "account_id", "octopusdeploy_aws_account.test", "id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "use_instance_role", "false"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role", "false"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "assumed_role_arn"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role_session_duration_seconds"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "default_worker_pool_id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "is_disabled", "false"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "tenanted_deployment_participation", "Untenanted"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "roles.#", "1"),
				),
			},
			{
				Config: full,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(awsEcsClusterDeploymentTargetAddress, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "name", newName),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "cluster_name", "other-cluster"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "region", "ap-southeast-2"),
					resource.TestCheckResourceAttrPair(awsEcsClusterDeploymentTargetAddress, "account_id", "octopusdeploy_aws_openid_connect_account.test", "id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "use_instance_role", "false"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role", "true"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assumed_role_arn", "arn:aws:iam::123456789012:role/deployer"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assumed_role_session", "octopus"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role_session_duration_seconds", "3600"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role_external_id", "external-id"),
					resource.TestCheckResourceAttrPair(awsEcsClusterDeploymentTargetAddress, "default_worker_pool_id", "octopusdeploy_static_worker_pool.test", "id"),
					resource.TestCheckResourceAttrPair(awsEcsClusterDeploymentTargetAddress, "machine_policy_id", "octopusdeploy_machine_policy.test", "id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "is_disabled", "true"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "tenanted_deployment_participation", "TenantedOrUntenanted"),
					resource.TestCheckResourceAttrPair(awsEcsClusterDeploymentTargetAddress, "tenants.0", "octopusdeploy_tenant.test", "id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "roles.#", "2"),
				),
			},
			{
				Config: full,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      awsEcsClusterDeploymentTargetAddress,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: removed,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "use_instance_role", "true"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role", "false"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "account_id"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "assumed_role_arn"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "assumed_role_session"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role_session_duration_seconds"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "assume_role_external_id"),
					resource.TestCheckNoResourceAttr(awsEcsClusterDeploymentTargetAddress, "default_worker_pool_id"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "is_disabled", "false"),
					resource.TestCheckResourceAttr(awsEcsClusterDeploymentTargetAddress, "tenants.#", "0"),
				),
			},
			{
				Config: removed,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestAccOctopusDeployAwsEcsClusterDeploymentTargetsDataSource(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := awsEcsClusterDeploymentTargetConfig(space, fmt.Sprintf(`
  name              = "%s"
  roles             = ["ecs"]
  cluster_name      = "my-cluster"
  region            = "us-east-1"
  use_instance_role = false
  account_id        = octopusdeploy_aws_account.test.id
`, name)) + `
resource "octopusdeploy_cloud_region_deployment_target" "other" {
  name         = "other"
  environments = [octopusdeploy_environment.test.id]
  roles        = ["ecs"]
}

data "octopusdeploy_aws_ecs_cluster_deployment_targets" "found" {
  roles      = ["ecs"]
  depends_on = [octopusdeploy_aws_ecs_cluster_deployment_target.test, octopusdeploy_cloud_region_deployment_target.other]
}
`
	found := "data.octopusdeploy_aws_ecs_cluster_deployment_targets.found"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(found, "aws_ecs_cluster_deployment_targets.#", "1"),
					resource.TestCheckResourceAttrPair(found, "aws_ecs_cluster_deployment_targets.0.id", awsEcsClusterDeploymentTargetAddress, "id"),
					resource.TestCheckResourceAttr(found, "aws_ecs_cluster_deployment_targets.0.name", name),
					resource.TestCheckResourceAttr(found, "aws_ecs_cluster_deployment_targets.0.cluster_name", "my-cluster"),
					resource.TestCheckResourceAttr(found, "aws_ecs_cluster_deployment_targets.0.region", "us-east-1"),
					resource.TestCheckResourceAttrPair(found, "aws_ecs_cluster_deployment_targets.0.account_id", "octopusdeploy_aws_account.test", "id"),
					resource.TestCheckResourceAttr(found, "aws_ecs_cluster_deployment_targets.0.use_instance_role", "false"),
				),
			},
		},
	})
}

func TestAccOctopusDeployAwsEcsClusterDeploymentTargetDeletedOutsideTerraform(t *testing.T) {
	space := NewTestSpace(t)
	config := awsEcsClusterDeploymentTargetConfig(space, fmt.Sprintf(`
  name              = "%s"
  roles             = ["ecs"]
  cluster_name      = "my-cluster"
  region            = "us-east-1"
  use_instance_role = false
  account_id        = octopusdeploy_aws_account.test.id
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)))

	testDeletedOutsideTerraform(t, config, awsEcsClusterDeploymentTargetAddress, deleteFromSpace(space.ID, awsEcsClusterDeploymentTargetAddress, "machines"))
}

// Importing the ID of another type of deployment target must report an error, not crash the provider.
func TestAccOctopusDeployAwsEcsClusterDeploymentTargetImportOfAnotherTypeIsRejected(t *testing.T) {
	space := NewTestSpace(t)
	other := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "%s"
}

resource "octopusdeploy_cloud_region_deployment_target" "other" {
  name         = "%s"
  environments = [octopusdeploy_environment.test.id]
  roles        = ["ecs"]
}
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))
	imported := other + `
resource "octopusdeploy_aws_ecs_cluster_deployment_target" "imported" {
  name              = "imported"
  environments      = [octopusdeploy_environment.test.id]
  roles             = ["ecs"]
  cluster_name      = "my-cluster"
  region            = "us-east-1"
  use_instance_role = true
}
`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: other},
			{
				Config:       imported,
				ResourceName: "octopusdeploy_aws_ecs_cluster_deployment_target.imported",
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return s.RootModule().Resources["octopusdeploy_cloud_region_deployment_target.other"].Primary.ID, nil
				},
				ExpectError: regexp.MustCompile(`is a None target, not an AWS ECS cluster`),
			},
		},
	})
}
