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
