# Refers to the parameters resource, so the WorkerPool parameter exists before the step uses it.
resource "octopusdeploy_platform_hub_project_template_process" "example" {
  git_ref       = octopusdeploy_platform_hub_project_template.example.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_parameters.example.template_slug

  elements = [
    {
      step = {
        name                 = "Say hello"
        type                 = "Octopus.Script"
        worker_pool_variable = "WorkerPool"
        execution_properties = {
          "Octopus.Action.RunOnServer"         = "true"
          "Octopus.Action.Script.ScriptSource" = "Inline"
          "Octopus.Action.Script.Syntax"       = "Bash"
          "Octopus.Action.Script.ScriptBody"   = "echo #{Greeting}"
        }
      }
    },
    # A slot, which projects fill with their own steps. Needs the flexible-project-templates feature toggle.
    # { slot = { name = "App steps", description = "Steps each project adds" } },
  ]
}
