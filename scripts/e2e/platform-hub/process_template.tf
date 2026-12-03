# A process template that the ordinary project uses as a step. Its steps print markers that run.sh looks for in the
# deployment's task log.

resource "octopusdeploy_platform_hub_process_template" "e2e" {
  git_ref            = local.git_ref
  name               = "${local.prefix} process template"
  description        = "Says hello and shows its account and certificate.${var.template_description_suffix}"
  change_description = "E2E process template from Terraform"
  icon               = { id = "rocket", color = "#3CA4F3" }

  parameters = [
    {
      name             = "WorkerPool"
      label            = "Worker pool"
      help_text        = "The worker pool the steps run on."
      display_settings = { "Octopus.ControlType" = "WorkerPool" }
    },
    {
      name             = "Message"
      label            = "Message"
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = "default message" }]
    },
    {
      name             = "ApiToken"
      label            = "API token"
      display_settings = { "Octopus.ControlType" = "Sensitive" }
      default_values   = [{ sensitive_value = "pt-sensitive-default" }]
    },
    {
      name             = "DeployAccount"
      label            = "Deployment account"
      display_settings = { "Octopus.ControlType" = "UsernamePasswordAccount" }
      default_values   = [{ value = octopusdeploy_platform_hub_username_password_account.deployer.id }]
    },
    {
      name             = "Certificate"
      label            = "Certificate"
      display_settings = { "Octopus.ControlType" = "Certificate" }
      default_values   = [{ value = octopusdeploy_platform_hub_certificate.e2e.id }]
    },
  ]

  steps = [
    {
      name                 = "PT greet"
      type                 = "Octopus.Script"
      worker_pool_variable = "WorkerPool"
      execution_properties = {
        "Octopus.Action.RunOnServer"         = "true"
        "Octopus.Action.Script.ScriptSource" = "Inline"
        "Octopus.Action.Script.Syntax"       = "Bash"
        "Octopus.Action.Script.ScriptBody"   = <<-EOT
          token="#{ApiToken}"
          echo "PT-STEP-GREET message=#{Message}"
          echo "PT-STEP-ACCOUNT username=#{DeployAccount.Username}"
          echo "PT-STEP-TOKEN length=$${#token}"
        EOT
      }
    },
    {
      name                 = "PT certificate"
      type                 = "Octopus.Script"
      worker_pool_variable = "WorkerPool"
      execution_properties = {
        "Octopus.Action.RunOnServer"         = "true"
        "Octopus.Action.Script.ScriptSource" = "Inline"
        "Octopus.Action.Script.Syntax"       = "Bash"
        "Octopus.Action.Script.ScriptBody"   = <<-EOT
          echo "PT-STEP-CERT thumbprint=#{Certificate.Thumbprint}"
        EOT
      }
    },
  ]

  depends_on = [octopusdeploy_platform_hub_version_control_username_password_settings.gitea]
}

resource "octopusdeploy_platform_hub_process_template_version" "v1" {
  git_ref = octopusdeploy_platform_hub_process_template.e2e.git_ref
  slug    = octopusdeploy_platform_hub_process_template.e2e.slug
  version = "1.0.0"
}

resource "octopusdeploy_platform_hub_process_template_share" "e2e" {
  git_ref   = octopusdeploy_platform_hub_process_template.e2e.git_ref
  slug      = octopusdeploy_platform_hub_process_template.e2e.slug
  space_ids = [octopusdeploy_space.e2e.id]
}
