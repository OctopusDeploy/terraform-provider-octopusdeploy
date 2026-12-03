# Publishes the template as it is on the branch after octopusdeploy_platform_hub_process_template.example writes it.
resource "octopusdeploy_platform_hub_process_template_version" "example" {
  git_ref = octopusdeploy_platform_hub_process_template.example.git_ref
  slug    = octopusdeploy_platform_hub_process_template.example.slug
  version = "1.0.0"
}
