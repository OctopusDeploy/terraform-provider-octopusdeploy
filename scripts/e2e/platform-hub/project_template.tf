# A project template that manages its channels and lifecycles, with a process step and a slot, parameters,
# variables and sensitive variables. The templated project in projects.tf is created from it.

resource "octopusdeploy_platform_hub_project_template" "e2e" {
  git_ref                  = local.git_ref
  name                     = "${local.prefix} project template"
  description              = "A web app deployed to the environments each project chooses.${var.template_description_suffix}"
  tenanted_deployment_mode = "TenantedOrUntenanted"
  change_description       = "E2E project template from Terraform"
  icon                     = { id = "cubes", color = "#9B59B6" }
  # Projects get the template's "default" lifecycle (a phase per Environments parameter), which Octopus creates with
  # the template. Pointing lifecycle_slug at fast_track would be a cycle (the lifecycle needs the template's slug),
  # so the Hotfix channel uses fast_track instead.

  depends_on = [octopusdeploy_platform_hub_version_control_username_password_settings.gitea]
}

resource "octopusdeploy_platform_hub_project_template_parameters" "e2e" {
  git_ref       = octopusdeploy_platform_hub_project_template.e2e.git_ref
  template_slug = octopusdeploy_platform_hub_project_template.e2e.slug
  parameters = [
    {
      name             = "Environments"
      label            = "Environments"
      display_settings = { "Octopus.ControlType" = "Environments" }
    },
    {
      name             = "WorkerPool"
      label            = "Worker pool"
      display_settings = { "Octopus.ControlType" = "WorkerPool" }
    },
    {
      name             = "Greeting"
      label            = "Greeting"
      help_text        = "What the deployment says."
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = "hello" }]
    },
    {
      name             = "ApiToken"
      label            = "API token"
      display_settings = { "Octopus.ControlType" = "Sensitive" }
    },
  ]
}

resource "octopusdeploy_platform_hub_project_template_process" "e2e" {
  git_ref       = octopusdeploy_platform_hub_project_template.e2e.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_parameters.e2e.template_slug
  elements = [
    {
      step = {
        name                 = "Template hello"
        type                 = "Octopus.Script"
        worker_pool_variable = "WorkerPool"
        execution_properties = {
          "Octopus.Action.RunOnServer"         = "true"
          "Octopus.Action.Script.ScriptSource" = "Inline"
          "Octopus.Action.Script.Syntax"       = "Bash"
          "Octopus.Action.Script.ScriptBody"   = <<-EOT
            token="#{ApiToken}"
            password="#{Password}"
            echo "PJT-STEP-HELLO greeting=#{Greeting} colour=#{Colour}"
            echo "PJT-STEP-SECRETS token=$${#token} password=$${#password}"
          EOT
        }
      }
    },
    { slot = { name = "App steps", description = "Steps each project adds" } },
  ]
}

resource "octopusdeploy_platform_hub_project_template_variables" "e2e" {
  git_ref       = octopusdeploy_platform_hub_project_template.e2e.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_process.e2e.template_slug
  variables = [
    { name = "Colour", value = "blue", description = "Colour in the chosen environments", scope = { EnvironmentParameter = ["Environments"] } },
    { name = "Colour", value = "grey" },
  ]
}

resource "octopusdeploy_platform_hub_project_template_sensitive_variables" "e2e" {
  template_slug = octopusdeploy_platform_hub_project_template.e2e.slug
  variables = [
    { name = "Password", value = "template-password", description = "A sensitive template variable" },
  ]
}

resource "octopusdeploy_platform_hub_project_template_lifecycle" "fast_track" {
  git_ref                  = local.git_ref
  template_slug            = octopusdeploy_platform_hub_project_template_parameters.e2e.template_slug
  name                     = "Fast track"
  slug                     = "fast-track"
  description              = "Straight to the chosen environments"
  release_retention_policy = { should_keep_forever = false, quantity_to_keep = 5, unit = "Items" }
  phases = [
    { name = "Everywhere", manual_environments = ["Environments"] },
  ]
}

resource "octopusdeploy_platform_hub_project_template_channel" "hotfix" {
  git_ref        = octopusdeploy_platform_hub_project_template.e2e.git_ref
  template_slug  = octopusdeploy_platform_hub_project_template.e2e.slug
  name           = "Hotfix"
  description    = "Urgent fixes"
  lifecycle_slug = octopusdeploy_platform_hub_project_template_lifecycle.fast_track.slug
}

resource "octopusdeploy_platform_hub_project_template_version" "v1" {
  git_ref       = octopusdeploy_platform_hub_project_template.e2e.git_ref
  slug          = octopusdeploy_platform_hub_project_template.e2e.slug
  version       = "1.0.0"
  release_notes = "First version"
  depends_on = [
    octopusdeploy_platform_hub_project_template_process.e2e,
    octopusdeploy_platform_hub_project_template_variables.e2e,
    octopusdeploy_platform_hub_project_template_sensitive_variables.e2e,
    octopusdeploy_platform_hub_project_template_channel.hotfix,
  ]
}

resource "octopusdeploy_platform_hub_project_template_share" "e2e" {
  git_ref   = octopusdeploy_platform_hub_project_template.e2e.git_ref
  slug      = octopusdeploy_platform_hub_project_template.e2e.slug
  space_ids = [octopusdeploy_space.e2e.id]
}
