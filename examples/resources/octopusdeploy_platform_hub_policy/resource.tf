# Each create or update is a commit to the branch. Manage the policy either here or by editing it in Git, not both.
resource "octopusdeploy_platform_hub_policy" "example" {
  git_ref            = "main"
  slug               = "require_change_ticket"
  name               = "Require a change ticket"
  description        = "Production deployments need a change ticket."
  violation_action   = "block"
  violation_reason   = "Add a change ticket to the release notes."
  change_description = "Update the change ticket policy from Terraform"

  # The package name must match the slug.
  scope_rego = <<-EOT
    package require_change_ticket

    default evaluate := false

    evaluate if {
      input.Environment.Name == "Production"
    }
  EOT

  conditions_rego = <<-EOT
    package require_change_ticket

    default result := {"allowed": false}

    result := {"allowed": true} if {
      contains(input.Release.Notes, "CHG")
    }
  EOT
}
