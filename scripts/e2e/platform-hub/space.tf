# The space the projects live in, and the ordinary space resources they use.

resource "octopusdeploy_space" "e2e" {
  name                 = "PH ${local.prefix}"
  description          = "Platform Hub end-to-end space, managed by scripts/e2e/platform-hub."
  space_managers_teams = ["teams-administrators"]
}

resource "octopusdeploy_environment" "development" {
  space_id = octopusdeploy_space.e2e.id
  name     = "Development"
}

resource "octopusdeploy_environment" "production" {
  space_id = octopusdeploy_space.e2e.id
  name     = "Production"
}

resource "octopusdeploy_lifecycle" "standard" {
  space_id = octopusdeploy_space.e2e.id
  name     = "Standard"

  phase {
    name                        = "Development"
    optional_deployment_targets = [octopusdeploy_environment.development.id]
  }

  phase {
    name                        = "Production"
    optional_deployment_targets = [octopusdeploy_environment.production.id]
  }
}

resource "octopusdeploy_project_group" "templated" {
  space_id    = octopusdeploy_space.e2e.id
  name        = "Templated projects"
  description = "Projects created from Platform Hub project templates."
}

resource "octopusdeploy_project_group" "ordinary" {
  space_id    = octopusdeploy_space.e2e.id
  name        = "Ordinary projects"
  description = "Projects that use Platform Hub process templates."
}

resource "octopusdeploy_username_password_account" "deployer" {
  space_id = octopusdeploy_space.e2e.id
  name     = "Deployer"
  username = "deployer"
  password = "space-account-password"
}

resource "octopusdeploy_nuget_feed" "packages" {
  space_id = octopusdeploy_space.e2e.id
  name     = "NuGet"
  feed_uri = "https://api.nuget.org/v3/index.json"
}

resource "octopusdeploy_machine_policy" "e2e" {
  space_id    = octopusdeploy_space.e2e.id
  name        = "E2E machine policy"
  description = "Not used by a target; checks the resource in a new space."
}

# Steps run on the space's default worker pool, which the server's built-in worker serves when the pool has no
# workers.
data "octopusdeploy_worker_pools" "default" {
  space_id = octopusdeploy_space.e2e.id
  name     = "Default Worker Pool"
}

locals {
  default_worker_pool_id = data.octopusdeploy_worker_pools.default.worker_pools[0].id
}
