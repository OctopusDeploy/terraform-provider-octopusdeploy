# Shares the template with two spaces. Destroying this resource unshares it.
resource "octopusdeploy_platform_hub_project_template_share" "example" {
  git_ref   = octopusdeploy_platform_hub_project_template.example.git_ref
  slug      = octopusdeploy_platform_hub_project_template.example.slug
  space_ids = ["Spaces-1", "Spaces-2"]
}

# Or share it with every space, including spaces created later:
#   share_with_all_spaces = true
