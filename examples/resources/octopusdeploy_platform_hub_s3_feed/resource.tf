resource "octopusdeploy_platform_hub_s3_feed" "example" {
  name                    = "Amazon S3 (OK to Delete)"
  use_machine_credentials = false
  access_key              = "aws-access-key"
  secret_key              = "aws-secret-key"
}
