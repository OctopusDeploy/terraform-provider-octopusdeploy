resource "octopusdeploy_platform_hub_aws_elastic_container_registry_feed" "example" {
  name   = "AWS Elastic Container Registry (OK to Delete)"
  region = "us-east-1"

  oidc_authentication = {
    role_arn         = "arn:aws:iam::123456789012:role/ecr-pull"
    session_duration = "3600"
    audience         = "sts.amazonaws.com"
    subject_keys     = ["space", "feed"]
  }
}
