# Each create or update is a commit to the branch. Manage the template either here or by editing it in Git, not both.
# The process, parameters, variables, channels and lifecycles are separate resources.
resource "octopusdeploy_platform_hub_project_template" "example" {
  git_ref                  = "templates"
  name                     = "Web app"
  description              = "A web app deployed to the environments each project chooses."
  tenanted_deployment_mode = "Untenanted"
  change_description       = "Update the web app template from Terraform"
  icon                     = { id = "rocket", color = "#3CA4F3" }
}
