# Octopus keeps sensitive variables out of Git and never returns their values, so they are kept in Terraform state.
resource "octopusdeploy_platform_hub_project_template_sensitive_variables" "example" {
  template_slug = octopusdeploy_platform_hub_project_template.example.slug

  variables = [
    { name = "DatabasePassword", value = var.database_password, description = "Password of the app database" },
  ]
}
