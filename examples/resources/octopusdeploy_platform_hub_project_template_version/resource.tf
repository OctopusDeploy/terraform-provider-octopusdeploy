# Publishes the template as it is on the branch after the resources that write it.
resource "octopusdeploy_platform_hub_project_template_version" "example" {
  git_ref       = octopusdeploy_platform_hub_project_template.example.git_ref
  slug          = octopusdeploy_platform_hub_project_template.example.slug
  version       = "1.0.0"
  release_notes = "First version"

  depends_on = [
    octopusdeploy_platform_hub_project_template_process.example,
    octopusdeploy_platform_hub_project_template_variables.example,
    octopusdeploy_platform_hub_project_template_sensitive_variables.example,
  ]
}
