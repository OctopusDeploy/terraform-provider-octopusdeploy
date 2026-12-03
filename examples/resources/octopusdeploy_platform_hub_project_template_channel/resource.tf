# Needs the project-template-lifecycles feature toggle.
resource "octopusdeploy_platform_hub_project_template_channel" "example" {
  git_ref        = octopusdeploy_platform_hub_project_template.example.git_ref
  template_slug  = octopusdeploy_platform_hub_project_template.example.slug
  name           = "Hotfix"
  description    = "Urgent fixes"
  lifecycle_slug = octopusdeploy_platform_hub_project_template_lifecycle.example.slug
}
