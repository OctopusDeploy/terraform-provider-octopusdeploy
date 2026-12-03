# Needs the project-template-lifecycles feature toggle. Phases list Environments parameters, not environment IDs.
resource "octopusdeploy_platform_hub_project_template_lifecycle" "example" {
  git_ref       = octopusdeploy_platform_hub_project_template.example.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_parameters.example.template_slug
  name          = "Fast track"
  slug          = "fast-track"

  release_retention_policy = { should_keep_forever = false, quantity_to_keep = 10, unit = "Items" }

  phases = [
    { name = "Everywhere", manual_environments = ["Environments"] },
  ]
}
