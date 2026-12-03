# A policy that applies to every deployment in the e2e space and finds them non-compliant (their releases have no
# "approved" note). It only warns, so the deployments still run, and Octopus records the evaluation as an event.

resource "octopusdeploy_platform_hub_policy" "release_notes" {
  git_ref            = local.git_ref
  slug               = local.policy_slug
  name               = "${local.prefix} release notes"
  description        = "Deployments in the e2e space should have approved release notes."
  violation_action   = "warn"
  violation_reason   = "The release notes do not say approved."
  change_description = "E2E policy from Terraform"

  scope_rego = <<-EOT
    package ${local.policy_slug}

    default evaluate := false

    evaluate if {
      input.Space.Name == "${octopusdeploy_space.e2e.name}"
    }
  EOT

  conditions_rego = <<-EOT
    package ${local.policy_slug}

    default result := {"allowed": false}

    result := {"allowed": true} if {
      contains(input.Release.Notes, "approved")
    }
  EOT

  depends_on = [octopusdeploy_platform_hub_version_control_username_password_settings.gitea]
}

resource "octopusdeploy_platform_hub_policy_version" "release_notes" {
  git_ref   = octopusdeploy_platform_hub_policy.release_notes.git_ref
  slug      = octopusdeploy_platform_hub_policy.release_notes.slug
  version   = "1.0.0"
  is_active = true
}
