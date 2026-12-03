resource "octopusdeploy_platform_hub_google_container_registry_feed" "example" {
  name     = "Google Container Registry (OK to Delete)"
  feed_uri = "https://gcr.io"
  username = "_json_key"
  password = file("service-account-key.json")
}
