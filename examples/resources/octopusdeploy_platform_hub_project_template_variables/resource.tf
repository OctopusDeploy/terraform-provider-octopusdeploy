# Owns all the variables of the template that are stored in Git.
resource "octopusdeploy_platform_hub_project_template_variables" "example" {
  git_ref       = octopusdeploy_platform_hub_project_template.example.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_parameters.example.template_slug

  variables = [
    { name = "Colour", value = "blue", description = "Colour for the environments parameter", scope = { EnvironmentParameter = ["Environments"] } },
    { name = "Colour", value = "grey" },
  ]
}
