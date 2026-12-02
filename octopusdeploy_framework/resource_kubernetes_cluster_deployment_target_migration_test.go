package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// kubernetesClusterTargetAccounts returns the accounts and certificate the Kubernetes cluster target tests
// authenticate with, plus the shared deployment target dependencies.
func kubernetesClusterTargetAccounts(name string) string {
	return deploymentTargetMigrationDependencies(name) + deploymentTargetMigrationAzureAccount(name) + fmt.Sprintf(`
		resource "octopusdeploy_username_password_account" "target" {
			name     = "username password %[1]s"
			username = "test-user"
		}

		resource "octopusdeploy_aws_account" "target" {
			name       = "aws %[1]s"
			access_key = "access-key"
			secret_key = "secret-key"
		}

		resource "octopusdeploy_gcp_account" "target" {
			name     = "gcp %[1]s"
			json_key = "json-key"
		}

		resource "octopusdeploy_certificate" "target" {
			name             = "certificate %[1]s"
			certificate_data = "%[2]s"
			password         = "unused"
		}
	`, name, testCertificateData)
}

// kubernetesClusterTargetAuthentications holds one fully configured block for each authentication type.
var kubernetesClusterTargetAuthentications = map[string]string{
	"authentication": `
			authentication {
				account_id = octopusdeploy_username_password_account.target.id
			}`,
	"aws_account_authentication": `
			aws_account_authentication {
				account_id                   = octopusdeploy_aws_account.target.id
				cluster_name                 = "aws-cluster"
				assume_role                  = true
				assume_role_external_id      = "external-id"
				assume_role_session_duration = 3600
				assumed_role_arn             = "arn:aws:iam::123456789012:role/octopus"
				assumed_role_session         = "octopus-session"
				# use_instance_role is left out: the server requires a blank account with it, and account_id is required.
			}`,
	"azure_service_principal_authentication": `
			azure_service_principal_authentication {
				account_id             = octopusdeploy_azure_service_principal.target.id
				cluster_name           = "aks-cluster"
				cluster_resource_group = "aks-resource-group"
				admin_login            = "true"
			}`,
	"certificate_authentication": `
			certificate_authentication {
				client_certificate = octopusdeploy_certificate.target.id
			}`,
	"gcp_account_authentication": `
			gcp_account_authentication {
				account_id                  = octopusdeploy_gcp_account.target.id
				cluster_name                = "gke-cluster"
				project                     = "gcp-project"
				region                      = "us-central1"
				zone                        = "us-central1-a"
				impersonate_service_account = true
				service_account_emails      = "octopus@gcp-project.iam.gserviceaccount.com"
				use_vm_service_account      = true
			}`,
	"pod_authentication": `
			pod_authentication {
				token_path = "/var/run/secrets/kubernetes.io/serviceaccount/token"
			}`,
}

// kubernetesClusterTargetConfig returns a Kubernetes cluster target with every optional attribute and the container
// block configured, authenticating with the given block. running_in_container is left out: Octopus Server ignores it
// and always returns false.
func kubernetesClusterTargetConfig(name string, authentication string) string {
	return kubernetesClusterTargetAccounts(name) + fmt.Sprintf(`
		resource "octopusdeploy_kubernetes_cluster_deployment_target" "target" {
			name                     = "kubernetes cluster %[1]s"
			cluster_url              = "https://k8s.example.com"
			cluster_certificate      = octopusdeploy_certificate.target.id
			cluster_certificate_path = "/etc/ssl/certs/cluster.pem"
			container_options        = "--network host"
			default_worker_pool_id   = "WorkerPools-1"
			namespace                = "production"
			skip_tls_verification    = true
			%[2]s

			container {
				feed_id = "Feeds-1"
				image   = "octopusdeploy/worker-tools:ubuntu.22.04"
			}
			%[3]s
		}`, name, deploymentTargetMigrationSharedAttributes, authentication)
}

func TestKubernetesClusterDeploymentTargetResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	for _, blockName := range []string{
		"authentication",
		"aws_account_authentication",
		"azure_service_principal_authentication",
		"certificate_authentication",
		"gcp_account_authentication",
		"pod_authentication",
	} {
		t.Run(blockName, func(t *testing.T) {
			useRegistryProviders(t)
			name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
			testKubernetesClusterDeploymentTargetMigration(t, kubernetesClusterTargetConfig(name, kubernetesClusterTargetAuthentications[blockName]))
		})
	}
}

func TestKubernetesClusterDeploymentTargetResourceMinimal_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := deploymentTargetMigrationDependencies(name) + fmt.Sprintf(`
		resource "octopusdeploy_username_password_account" "target" {
			name     = "username password %[1]s"
			username = "test-user"
		}

		resource "octopusdeploy_kubernetes_cluster_deployment_target" "target" {
			name         = "kubernetes cluster %[1]s"
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
			cluster_url  = "https://k8s.example.com"

			authentication {
				account_id = octopusdeploy_username_password_account.target.id
			}
		}`, name)

	testKubernetesClusterDeploymentTargetMigration(t, config)
}

func testKubernetesClusterDeploymentTargetMigration(t *testing.T, config string) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed("octopusdeploy_kubernetes_cluster_deployment_target"),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

func TestKubernetesClusterDeploymentTargetsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	config := fmt.Sprintf(`
		data "octopusdeploy_kubernetes_cluster_deployment_targets" "missing" {
			%s
		}

		resource "terraform_data" "targets" {
			input = data.octopusdeploy_kubernetes_cluster_deployment_targets.missing.kubernetes_cluster_deployment_targets
		}`, deploymentTargetsMissingFilters(acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)))

	resource.Test(t, resource.TestCase{
		PreCheck: func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
