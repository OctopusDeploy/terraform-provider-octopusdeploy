# The projects that use the templates, with a few ordinary resources around them.

# --- A project created from the project template ---

resource "octopusdeploy_project" "templated" {
  space_id         = octopusdeploy_space.e2e.id
  name             = "Templated web app"
  project_group_id = octopusdeploy_project_group.templated.id
  # The template manages channels and lifecycles, so the project takes the template's lifecycle by its slug.
  lifecycle_id = "default"
  project_template = {
    slug         = octopusdeploy_platform_hub_project_template.e2e.slug
    version_mask = "1.x"
  }
  depends_on = [
    octopusdeploy_platform_hub_project_template_version.v1,
    octopusdeploy_platform_hub_project_template_share.e2e,
  ]
}

resource "octopusdeploy_project_template_parameter_values" "templated" {
  space_id   = octopusdeploy_space.e2e.id
  project_id = octopusdeploy_project.templated.id
  values = {
    Environments = join(",", [octopusdeploy_environment.development.id, octopusdeploy_environment.production.id])
    WorkerPool   = local.default_worker_pool_id
    Greeting     = "hi from the templated project"
  }
  sensitive_values = {
    ApiToken = "templated-project-token"
  }
}

resource "octopusdeploy_tenant" "customer" {
  space_id    = octopusdeploy_space.e2e.id
  name        = "Customer A"
  description = "Connected to the templated project."
}

resource "octopusdeploy_tenant_project" "customer_templated" {
  space_id        = octopusdeploy_space.e2e.id
  tenant_id       = octopusdeploy_tenant.customer.id
  project_id      = octopusdeploy_project.templated.id
  environment_ids = [octopusdeploy_environment.development.id]
  # The environments come from the parameter values.
  depends_on = [octopusdeploy_project_template_parameter_values.templated]
}

# --- An ordinary project whose deployment process uses the process template ---

resource "octopusdeploy_project" "ordinary" {
  space_id         = octopusdeploy_space.e2e.id
  name             = "Ordinary app"
  project_group_id = octopusdeploy_project_group.ordinary.id
  lifecycle_id     = octopusdeploy_lifecycle.standard.id
}

resource "octopusdeploy_variable" "project_greeting" {
  space_id = octopusdeploy_space.e2e.id
  owner_id = octopusdeploy_project.ordinary.id
  name     = "ProjectGreeting"
  type     = "String"
  value    = var.project_greeting
}

resource "octopusdeploy_variable" "project_secret" {
  space_id        = octopusdeploy_space.e2e.id
  owner_id        = octopusdeploy_project.ordinary.id
  name            = "ProjectSecret"
  type            = "Sensitive"
  is_sensitive    = true
  sensitive_value = "ordinary-project-secret"
}

resource "octopusdeploy_process" "ordinary" {
  space_id   = octopusdeploy_space.e2e.id
  project_id = octopusdeploy_project.ordinary.id
}

# A process template usage: a step with the action type Octopus.ProcessTemplate whose properties name the template,
# the versions it may use, and the values of the template's parameters (by parameter name). The sensitive ApiToken
# parameter is bound to a sensitive project variable (execution_properties cannot hold a sensitive value). The account
# and certificate parameters keep their defaults, the Platform Hub account and certificate.
resource "octopusdeploy_process_step" "use_process_template" {
  space_id   = octopusdeploy_space.e2e.id
  process_id = octopusdeploy_process.ordinary.id
  name       = "Use the process template"
  type       = "Octopus.ProcessTemplate"
  execution_properties = {
    "Octopus.Action.ProcessTemplate.Reference.Slug"        = octopusdeploy_platform_hub_process_template.e2e.slug
    "Octopus.Action.ProcessTemplate.Reference.VersionMask" = "1.X"
    "WorkerPool"                                           = local.default_worker_pool_id
    "Message"                                              = "#{ProjectGreeting}"
    "ApiToken"                                             = "#{ProjectSecret}"
  }
  depends_on = [
    octopusdeploy_platform_hub_process_template_version.v1,
    octopusdeploy_platform_hub_process_template_share.e2e,
  ]
}

resource "octopusdeploy_process_step" "project_script" {
  space_id       = octopusdeploy_space.e2e.id
  process_id     = octopusdeploy_process.ordinary.id
  name           = "Project script"
  type           = "Octopus.Script"
  worker_pool_id = local.default_worker_pool_id
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "true"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = <<-EOT
      secret="#{ProjectSecret}"
      echo "PROJECT-STEP greeting=#{ProjectGreeting} secret=$${#secret}"
    EOT
  }
}

resource "octopusdeploy_process_steps_order" "ordinary" {
  space_id   = octopusdeploy_space.e2e.id
  process_id = octopusdeploy_process.ordinary.id
  steps = [
    octopusdeploy_process_step.use_process_template.id,
    octopusdeploy_process_step.project_script.id,
  ]
}

# Disabled so it never deploys during a run. (octopusdeploy_project_deployment_target_trigger has no space_id and only
# works in the provider's space.)
resource "octopusdeploy_project_scheduled_trigger" "nightly" {
  space_id    = octopusdeploy_space.e2e.id
  project_id  = octopusdeploy_project.ordinary.id
  name        = "Nightly to Development"
  description = "Deploys the latest release to Development every night."
  is_disabled = true
  timezone    = "UTC"

  deploy_latest_release_action {
    source_environment_id      = octopusdeploy_environment.development.id
    destination_environment_id = octopusdeploy_environment.development.id
  }

  once_daily_schedule {
    start_time   = "2026-01-01T02:00:00"
    days_of_week = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]
  }
}
