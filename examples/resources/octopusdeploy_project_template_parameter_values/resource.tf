# A project created from a published and shared project template.
resource "octopusdeploy_project" "web_app" {
  name             = "Web app"
  lifecycle_id     = "Lifecycles-1"
  project_group_id = "ProjectGroups-1"

  project_template = {
    slug         = octopusdeploy_platform_hub_project_template.example.slug
    version_mask = "1.x"
  }

  depends_on = [
    octopusdeploy_platform_hub_project_template_version.example,
    octopusdeploy_platform_hub_project_template_share.example,
  ]
}

resource "octopusdeploy_project_template_parameter_values" "web_app" {
  project_id = octopusdeploy_project.web_app.id

  values = {
    Environments = "Environments-1,Environments-2"
    WorkerPool   = "WorkerPools-1"
    Greeting     = "hi"
  }
  sensitive_values = {
    ApiToken = var.api_token
  }
}
