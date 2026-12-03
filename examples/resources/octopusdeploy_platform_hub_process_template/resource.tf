# Each create or update is a commit to the branch. Manage the template either here or by editing it in Git, not both.
resource "octopusdeploy_platform_hub_process_template" "example" {
  git_ref            = "templates"
  name               = "Deploy a web app"
  description        = "Deploys a package to the web servers, then runs a smoke test."
  change_description = "Update the web app template from Terraform"
  icon               = { id = "rocket", color = "#3CA4F3" }

  parameters = [
    {
      name             = "WorkerPool"
      label            = "Worker pool"
      help_text        = "The worker pool that runs the smoke test."
      display_settings = { "Octopus.ControlType" = "WorkerPool" }
    },
    {
      name             = "Feed"
      label            = "Package feed"
      display_settings = { "Octopus.ControlType" = "Feed" }
    },
    {
      name             = "SmokeTestUrl"
      label            = "Smoke test URL"
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = "https://localhost/health" }]
    },
    {
      name             = "ApiToken"
      label            = "API token"
      is_optional      = true
      display_settings = { "Octopus.ControlType" = "Sensitive" }
      default_values   = [{ sensitive_value = var.api_token }]
    },
    {
      # Account parameters can have a default value per environment, given as <space ID>/<environment ID>.
      name             = "Account"
      label            = "Deployment account"
      display_settings = { "Octopus.ControlType" = "UsernamePasswordAccount" }
      default_values = [
        { value = octopusdeploy_platform_hub_username_password_account.default.id },
        {
          value = octopusdeploy_platform_hub_username_password_account.production.id
          scope = { Environment = ["Spaces-1/Environments-3"] }
        },
      ]
    },
  ]

  # Steps use the attributes of octopusdeploy_process_step.
  steps = [
    {
      name            = "Deploy package"
      type            = "Octopus.TentaclePackage"
      properties      = { "Octopus.Action.TargetRoles" = "web" }
      primary_package = { package_id = "MyWebApp", feed_id = "#{Feed}" }
    },
    {
      name                 = "Smoke test"
      type                 = "Octopus.Script"
      worker_pool_variable = "WorkerPool"
      execution_properties = {
        "Octopus.Action.RunOnServer"         = "true"
        "Octopus.Action.Script.ScriptSource" = "Inline"
        "Octopus.Action.Script.Syntax"       = "Bash"
        "Octopus.Action.Script.ScriptBody"   = "curl --fail #{SmokeTestUrl}"
      }
    },
  ]
}
