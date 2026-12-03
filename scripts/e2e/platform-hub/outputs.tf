# run.sh reads these to deploy the projects and check what is left after destroy.

output "space_id" {
  value = octopusdeploy_space.e2e.id
}

output "space_name" {
  value = octopusdeploy_space.e2e.name
}

output "environment_name" {
  value = octopusdeploy_environment.development.name
}

output "templated_project_id" {
  value = octopusdeploy_project.templated.id
}

output "ordinary_project_id" {
  value = octopusdeploy_project.ordinary.id
}

output "templated_project_name" {
  value = octopusdeploy_project.templated.name
}

output "ordinary_project_name" {
  value = octopusdeploy_project.ordinary.name
}

output "tenant_name" {
  value = octopusdeploy_tenant.customer.name
}

output "process_template_slug" {
  value = octopusdeploy_platform_hub_process_template.e2e.slug
}

output "project_template_slug" {
  value = octopusdeploy_platform_hub_project_template.e2e.slug
}

output "policy_slug" {
  value = octopusdeploy_platform_hub_policy.release_notes.slug
}

output "platform_hub_account_ids" {
  value = [
    octopusdeploy_platform_hub_username_password_account.deployer.id,
    octopusdeploy_platform_hub_aws_account.aws.id,
  ]
}

output "platform_hub_feed_ids" {
  value = [
    octopusdeploy_platform_hub_docker_container_registry_feed.docker.id,
    octopusdeploy_platform_hub_nuget_feed.nuget.id,
  ]
}

output "platform_hub_certificate_id" {
  value = octopusdeploy_platform_hub_certificate.e2e.id
}

output "platform_hub_git_credential_id" {
  value = octopusdeploy_platform_hub_git_credential.gitea.id
}
