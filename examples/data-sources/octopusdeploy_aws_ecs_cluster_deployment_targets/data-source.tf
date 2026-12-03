data "octopusdeploy_aws_ecs_cluster_deployment_targets" "example" {
  environments = ["Environments-123"]
  partial_name = "ECS"
  skip         = 5
  take         = 100
}
