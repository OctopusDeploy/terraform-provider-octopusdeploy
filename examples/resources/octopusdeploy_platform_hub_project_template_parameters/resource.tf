# Owns all the parameters of the template. Projects created from it give them values with
# octopusdeploy_project_template_parameter_values.
resource "octopusdeploy_platform_hub_project_template_parameters" "example" {
  git_ref       = octopusdeploy_platform_hub_project_template.example.git_ref
  template_slug = octopusdeploy_platform_hub_project_template.example.slug

  parameters = [
    {
      name             = "Environments"
      label            = "Environments"
      display_settings = { "Octopus.ControlType" = "Environments" }
    },
    {
      name             = "WorkerPool"
      label            = "Worker pool"
      display_settings = { "Octopus.ControlType" = "WorkerPool" }
    },
    {
      name             = "Greeting"
      label            = "Greeting"
      help_text        = "What the deployment says."
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = "hello" }]
    },
    {
      name             = "ApiToken"
      label            = "API token"
      display_settings = { "Octopus.ControlType" = "Sensitive" }
    },
  ]
}
