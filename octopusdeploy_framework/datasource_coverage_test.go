package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Data sources that had no test: each test creates the object, reads it back through the data source and checks it.

func TestAccDataSourceGitCredentials(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	data := "data.octopusdeploy_git_credentials.found"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_git_credential" "credential" {
					name     = "%[1]s"
					username = "git_user"
					password = "secret_password"
				}

				data "octopusdeploy_git_credentials" "found" {
					name       = octopusdeploy_git_credential.credential.name
					depends_on = [octopusdeploy_git_credential.credential]
				}`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(data, "git_credentials.#", "1"),
				resource.TestCheckResourceAttr(data, "git_credentials.0.name", name),
				resource.TestCheckResourceAttr(data, "git_credentials.0.username", "git_user"),
				resource.TestCheckResourceAttrPair(data, "git_credentials.0.id", "octopusdeploy_git_credential.credential", "id"),
			),
		}},
	})
}

func TestAccDataSourceMachineProxies(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	data := "data.octopusdeploy_machine_proxies.found"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_machine_proxy" "proxy" {
					name     = "%[1]s"
					host     = "proxy.example.com"
					username = "proxy_user"
					password = "proxy_password"
					port     = 3128
				}

				data "octopusdeploy_machine_proxies" "found" {
					partial_name = octopusdeploy_machine_proxy.proxy.name
					depends_on   = [octopusdeploy_machine_proxy.proxy]
				}`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(data, "machine_proxies.#", "1"),
				resource.TestCheckResourceAttr(data, "machine_proxies.0.name", name),
				resource.TestCheckResourceAttr(data, "machine_proxies.0.host", "proxy.example.com"),
				resource.TestCheckResourceAttr(data, "machine_proxies.0.port", "3128"),
				resource.TestCheckResourceAttrPair(data, "machine_proxies.0.id", "octopusdeploy_machine_proxy.proxy", "id"),
			),
		}},
	})
}

func TestAccDataSourceTenantProjects(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	data := "data.octopusdeploy_tenant_projects.found"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_environment" "environment" {
					name = "environment %[1]s"
				}

				resource "octopusdeploy_project" "project" {
					name             = "project %[1]s"
					lifecycle_id     = "Lifecycles-1"
					project_group_id = "ProjectGroups-1"
				}

				resource "octopusdeploy_tenant" "tenant" {
					name = "tenant %[1]s"
				}

				resource "octopusdeploy_tenant_project" "link" {
					tenant_id       = octopusdeploy_tenant.tenant.id
					project_id      = octopusdeploy_project.project.id
					environment_ids = [octopusdeploy_environment.environment.id]
				}

				data "octopusdeploy_tenant_projects" "found" {
					tenant_ids = [octopusdeploy_tenant.tenant.id]
					depends_on = [octopusdeploy_tenant_project.link]
				}`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(data, "tenant_projects.#", "1"),
				resource.TestCheckResourceAttrPair(data, "tenant_projects.0.tenant_id", "octopusdeploy_tenant.tenant", "id"),
				resource.TestCheckResourceAttrPair(data, "tenant_projects.0.project_id", "octopusdeploy_project.project", "id"),
				resource.TestCheckResourceAttr(data, "tenant_projects.0.environment_ids.#", "1"),
			),
		}},
	})
}

func TestAccDataSourceVariables(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	data := "data.octopusdeploy_variables.found"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_library_variable_set" "set" {
					name = "set %[1]s"
				}

				resource "octopusdeploy_variable" "variable" {
					owner_id    = octopusdeploy_library_variable_set.set.id
					name        = "Variable%[1]s"
					type        = "String"
					value       = "the value"
					description = "a description"
				}

				data "octopusdeploy_variables" "found" {
					owner_id   = octopusdeploy_library_variable_set.set.id
					name       = octopusdeploy_variable.variable.name
					scope      = []
					depends_on = [octopusdeploy_variable.variable]
				}`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair(data, "id", "octopusdeploy_variable.variable", "id"),
				resource.TestCheckResourceAttr(data, "value", "the value"),
				resource.TestCheckResourceAttr(data, "description", "a description"),
				resource.TestCheckResourceAttr(data, "type", "String"),
			),
		}},
	})
}

func TestAccDataSourceDeploymentTargets(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	target := "octopusdeploy_cloud_region_deployment_target.target"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_environment" "environment" {
					name = "environment %[1]s"
				}

				resource "octopusdeploy_cloud_region_deployment_target" "target" {
					name                   = "target %[1]s"
					environments           = [octopusdeploy_environment.environment.id]
					roles                  = ["cloud-region"]
					default_worker_pool_id = "WorkerPools-1"
				}

				data "octopusdeploy_deployment_targets" "found" {
					partial_name = octopusdeploy_cloud_region_deployment_target.target.name
					depends_on   = [octopusdeploy_cloud_region_deployment_target.target]
				}

				data "octopusdeploy_cloud_region_deployment_targets" "found" {
					partial_name = octopusdeploy_cloud_region_deployment_target.target.name
					depends_on   = [octopusdeploy_cloud_region_deployment_target.target]
				}

				data "octopusdeploy_machine" "found" {
					name       = octopusdeploy_cloud_region_deployment_target.target.name
					depends_on = [octopusdeploy_cloud_region_deployment_target.target]
				}`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("data.octopusdeploy_deployment_targets.found", "deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_deployment_targets.found", "deployment_targets.0.id", target, "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_cloud_region_deployment_targets.found", "cloud_region_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_cloud_region_deployment_targets.found", "cloud_region_deployment_targets.0.id", target, "id"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_machine.found", "id", target, "id"),
			),
		}},
	})
}

func TestAccDataSourceTentacleAndOfflineDeploymentTargets(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	listening := "octopusdeploy_listening_tentacle_deployment_target.listening"
	polling := "octopusdeploy_polling_tentacle_deployment_target.polling"
	offline := "octopusdeploy_offline_package_drop_deployment_target.offline"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_environment" "environment" {
					name = "environment %[1]s"
				}

				resource "octopusdeploy_listening_tentacle_deployment_target" "listening" {
					name         = "listening %[1]s"
					tentacle_url = "https://listening.example.com:10933/"
					thumbprint   = "8A7E6157A34158EDA1B5127CB027B2A267760A4F"
					environments = [octopusdeploy_environment.environment.id]
					roles        = ["listening-role"]
				}

				resource "octopusdeploy_polling_tentacle_deployment_target" "polling" {
					name         = "polling %[1]s"
					tentacle_url = "poll://abcdefghijklmnopqrst/"
					thumbprint   = "9B7E6157A34158EDA1B5127CB027B2A267760A4F"
					environments = [octopusdeploy_environment.environment.id]
					roles        = ["polling-role"]
				}

				resource "octopusdeploy_offline_package_drop_deployment_target" "offline" {
					name                   = "offline %[1]s"
					environments           = [octopusdeploy_environment.environment.id]
					roles                  = ["offline-role"]
					applications_directory = "C:\\Applications"
					working_directory      = "C:\\Octopus"

					sensitive_variables_encryption_password = "Password01!"

					destination {
						destination_type = "FileSystem"
						drop_folder_path = "C:\\Drop"
					}
				}

				data "octopusdeploy_listening_tentacle_deployment_targets" "found" {
					partial_name = octopusdeploy_listening_tentacle_deployment_target.listening.name
					depends_on   = [octopusdeploy_listening_tentacle_deployment_target.listening]
				}

				data "octopusdeploy_polling_tentacle_deployment_targets" "found" {
					partial_name = octopusdeploy_polling_tentacle_deployment_target.polling.name
					depends_on   = [octopusdeploy_polling_tentacle_deployment_target.polling]
				}

				data "octopusdeploy_offline_package_drop_deployment_targets" "found" {
					partial_name = octopusdeploy_offline_package_drop_deployment_target.offline.name
					depends_on   = [octopusdeploy_offline_package_drop_deployment_target.offline]
				}

				data "octopusdeploy_machine" "listening" {
					name       = octopusdeploy_listening_tentacle_deployment_target.listening.name
					depends_on = [octopusdeploy_listening_tentacle_deployment_target.listening]
				}`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("data.octopusdeploy_listening_tentacle_deployment_targets.found", "listening_tentacle_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_listening_tentacle_deployment_targets.found", "listening_tentacle_deployment_targets.0.id", listening, "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_polling_tentacle_deployment_targets.found", "polling_tentacle_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_polling_tentacle_deployment_targets.found", "polling_tentacle_deployment_targets.0.id", polling, "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_offline_package_drop_deployment_targets.found", "offline_package_drop_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_offline_package_drop_deployment_targets.found", "offline_package_drop_deployment_targets.0.id", offline, "id"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_machine.listening", "id", listening, "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_machine.listening", "endpoint_thumbprint", "8A7E6157A34158EDA1B5127CB027B2A267760A4F"),
			),
		}},
	})
}

// testCertificateData is a public certificate (no private key) also used by the certificate resource tests.
const testCertificateData = "MIIDiDCCAnACCQDXHofnqz05ITANBgkqhkiG9w0BAQsFADCBhTELMAkGA1UEBhMCVVMxETAPBgNVBAgMCE9rbGFob21hMQ8wDQYDVQQHDAZOb3JtYW4xEzARBgNVBAoMCk1vb25zd2l0Y2gxGTAXBgNVBAMMEGRlbW8ub2N0b3B1cy5jb20xIjAgBgkqhkiG9w0BCQEWE2plZmZAbW9vbnN3aXRjaC5jb20wHhcNMTkwNjE0MjExMzI1WhcNMjAwNjEzMjExMzI1WjCBhTELMAkGA1UEBhMCVVMxETAPBgNVBAgMCE9rbGFob21hMQ8wDQYDVQQHDAZOb3JtYW4xEzARBgNVBAoMCk1vb25zd2l0Y2gxGTAXBgNVBAMMEGRlbW8ub2N0b3B1cy5jb20xIjAgBgkqhkiG9w0BCQEWE2plZmZAbW9vbnN3aXRjaC5jb20wggEiMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIBAQDSTiD0OHyFDMH9O+d/h3AiqcuvpvUgRkKjf+whZ6mVlQnGkvPddRTUY48xCEaQ4QD1MAVJcGaJ2PU4NxwhrQgHqWW8TQkAZESL4wfzSwIKO2NX/I2tWqyv7a0uA/WdtlWQye+2oPV5rCnS0kM75X+gjEwOTpFh/ryS6KhMPFDb0zeNGREdg6564FdxWSvN4ppUZMqhvMpfzM7rsDWqEzYsMaQ4CNJDFdWkG89D4j5qk4b4Qb4m+l7QINdmYIXf4qO/0LE1WcfIkCpAS65tjc/hefIHmYtj/E/ijoNJbWKZDK3WLZg3zq99Ipqv/9DFvSiMQFBhZT0jO2B5d5zBUuIHAgMBAAEwDQYJKoZIhvcNAQELBQADggEBAKsa4gaW7GhByu8aq56h99DaIl1LauI5WMVH8Q9Qpapho2VLRIpfwGeI5eENFoXwuKrnJp1ncsCqGnMQnugQHS+SrruS3Yyl0Uog4Zak9GbbK6qn+olx7GNJbsckmD371lqQOaKITLqYzK6kTc7/v8Cv0BwHFCBda1OCrmeVBSaarucPxZhGxzLAielzHHdlkZFQT/oO2VR3thhURIqtni7jVQ2MoeZF1ccvmAfVbzr/QnlNe/jrcmyPYymuF2JyrezzIjlKuiDhalKqwqkCHpOOgzV4y6BFuS+0w3DS8pa07nUudZ6E0kZzvhjjiyAx/sBdX6ZDdUjP9TDJMM4f5YA="

func TestAccDataSourceCertificatesAndCloudTargets(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				resource "octopusdeploy_environment" "environment" {
					name = "environment %[1]s"
				}

				resource "octopusdeploy_certificate" "certificate" {
					name             = "certificate %[1]s"
					certificate_data = "%[2]s"
					password         = "unused"
				}

				resource "octopusdeploy_username_password_account" "k8s" {
					name     = "k8s %[1]s"
					username = "test-user"
				}

				resource "octopusdeploy_kubernetes_cluster_deployment_target" "k8s" {
					name                  = "k8s %[1]s"
					cluster_url           = "https://k8s.example.com"
					environments          = [octopusdeploy_environment.environment.id]
					roles                 = ["k8s-cluster"]
					skip_tls_verification = true

					authentication {
						account_id = octopusdeploy_username_password_account.k8s.id
					}
				}

				resource "octopusdeploy_azure_service_principal" "azure" {
					name            = "azure %[1]s"
					application_id  = "00000000-1111-2222-3333-444444444444"
					password        = "test-client-secret"
					subscription_id = "00000000-1111-2222-3333-444444444444"
					tenant_id       = "00000000-1111-2222-3333-444444444444"
				}

				resource "octopusdeploy_azure_web_app_deployment_target" "web_app" {
					name                = "web app %[1]s"
					environments        = [octopusdeploy_environment.environment.id]
					roles               = ["azure-web-app"]
					account_id          = octopusdeploy_azure_service_principal.azure.id
					resource_group_name = "resource-group"
					web_app_name        = "web-app"
				}

				resource "octopusdeploy_azure_service_fabric_cluster_deployment_target" "fabric" {
					name                = "fabric %[1]s"
					environments        = [octopusdeploy_environment.environment.id]
					roles               = ["azure-service-fabric"]
					connection_endpoint = "fabric.example.com:19000"
				}

				resource "octopusdeploy_ssh_key_account" "ssh" {
					name             = "ssh %[1]s"
					username         = "testuser"
					private_key_file = "%[3]s"
				}

				resource "octopusdeploy_ssh_connection_deployment_target" "ssh" {
					name         = "ssh %[1]s"
					environments = [octopusdeploy_environment.environment.id]
					roles        = ["ssh"]
					host         = "ssh.example.com"
					port         = 22
					fingerprint  = "SHA256:abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"
					account_id   = octopusdeploy_ssh_key_account.ssh.id
				}

				data "octopusdeploy_certificates" "found" {
					partial_name = octopusdeploy_certificate.certificate.name
					depends_on   = [octopusdeploy_certificate.certificate]
				}

				data "octopusdeploy_kubernetes_cluster_deployment_targets" "found" {
					partial_name = octopusdeploy_kubernetes_cluster_deployment_target.k8s.name
					depends_on   = [octopusdeploy_kubernetes_cluster_deployment_target.k8s]
				}

				data "octopusdeploy_azure_web_app_deployment_targets" "found" {
					partial_name = octopusdeploy_azure_web_app_deployment_target.web_app.name
					depends_on   = [octopusdeploy_azure_web_app_deployment_target.web_app]
				}

				data "octopusdeploy_azure_service_fabric_cluster_deployment_targets" "found" {
					partial_name = octopusdeploy_azure_service_fabric_cluster_deployment_target.fabric.name
					depends_on   = [octopusdeploy_azure_service_fabric_cluster_deployment_target.fabric]
				}

				data "octopusdeploy_ssh_connection_deployment_targets" "found" {
					partial_name = octopusdeploy_ssh_connection_deployment_target.ssh.name
					depends_on   = [octopusdeploy_ssh_connection_deployment_target.ssh]
				}`, name, testCertificateData, "-----BEGIN OPENSSH PRIVATE KEY-----\\nb3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAABAAAAFwAAAAdzc2gtcn\\nNhAAAAAwEAAQAAAQEA0VktClrpGk8ijTETjc7+Nzgu+rzVNAzRYRbOXZw4/rZAoYgEXA\\nJgKa4KWAkp6Kn++vZJ7Uk8l1XrzWcTfKG4+KxNdGEPqe+n5Sxv4zWoE5n7GQZJ+hYn\\n7Q5Z0Sv1Z1M2Z2F2N+/ZqZ7Y9J3YXX5TfjD0oV8fAJ0xN7DQAA5S/4DQAA5S/4DQ\\nYQ==\\n-----END OPENSSH PRIVATE KEY-----"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("data.octopusdeploy_certificates.found", "certificates.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_certificates.found", "certificates.0.id", "octopusdeploy_certificate.certificate", "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_kubernetes_cluster_deployment_targets.found", "kubernetes_cluster_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_kubernetes_cluster_deployment_targets.found", "kubernetes_cluster_deployment_targets.0.id", "octopusdeploy_kubernetes_cluster_deployment_target.k8s", "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_azure_web_app_deployment_targets.found", "azure_web_app_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_azure_web_app_deployment_targets.found", "azure_web_app_deployment_targets.0.id", "octopusdeploy_azure_web_app_deployment_target.web_app", "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_azure_service_fabric_cluster_deployment_targets.found", "azure_service_fabric_cluster_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_azure_service_fabric_cluster_deployment_targets.found", "azure_service_fabric_cluster_deployment_targets.0.id", "octopusdeploy_azure_service_fabric_cluster_deployment_target.fabric", "id"),
				resource.TestCheckResourceAttr("data.octopusdeploy_ssh_connection_deployment_targets.found", "ssh_connection_deployment_targets.#", "1"),
				resource.TestCheckResourceAttrPair("data.octopusdeploy_ssh_connection_deployment_targets.found", "ssh_connection_deployment_targets.0.id", "octopusdeploy_ssh_connection_deployment_target.ssh", "id"),
			),
		}},
	})
}
