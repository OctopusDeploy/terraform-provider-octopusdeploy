# Publishes the policy as it is on the branch after octopusdeploy_platform_hub_policy.example writes it, and activates it.
resource "octopusdeploy_platform_hub_policy_version" "example" {
  git_ref   = octopusdeploy_platform_hub_policy.example.git_ref
  slug      = octopusdeploy_platform_hub_policy.example.slug
  version   = "1.0.0"
  is_active = true

  # Changing the version publishes a new one. This activates the new version before the old one is deactivated.
  lifecycle {
    create_before_destroy = true
  }
}
