resource "octopusdeploy_platform_hub_gcs_storage_feed" "example" {
  name                     = "Google Cloud Storage (OK to Delete)"
  use_service_account_key  = true
  service_account_json_key = file("service-account-key.json")
  project                  = "my-gcp-project"
}
