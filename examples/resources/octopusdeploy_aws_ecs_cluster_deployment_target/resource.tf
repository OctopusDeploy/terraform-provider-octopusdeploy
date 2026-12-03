resource "octopusdeploy_aws_account" "example" {
  name       = "AWS Account"
  access_key = "access-key"
  secret_key = "secret-key"
}

# account_id is only used when use_instance_role is false.
resource "octopusdeploy_aws_ecs_cluster_deployment_target" "account" {
  name              = "ECS Cluster (OK to Delete)"
  environments      = ["Environments-123"]
  roles             = ["ecs"]
  cluster_name      = "my-cluster"
  region            = "us-east-1"
  use_instance_role = false
  account_id        = octopusdeploy_aws_account.example.id
}

# Authenticate with the worker's EC2 instance role (the default), then assume another role.
resource "octopusdeploy_aws_ecs_cluster_deployment_target" "instance_role" {
  name                                 = "ECS Cluster with an assumed role (OK to Delete)"
  environments                         = ["Environments-123"]
  roles                                = ["ecs"]
  cluster_name                         = "my-cluster"
  region                               = "us-east-1"
  use_instance_role                    = true
  assume_role                          = true
  assumed_role_arn                     = "arn:aws:iam::123456789012:role/deployer"
  assumed_role_session                 = "octopus"
  assume_role_session_duration_seconds = 3600
  default_worker_pool_id               = "WorkerPools-123"
  tenanted_deployment_participation    = "Untenanted"
}
