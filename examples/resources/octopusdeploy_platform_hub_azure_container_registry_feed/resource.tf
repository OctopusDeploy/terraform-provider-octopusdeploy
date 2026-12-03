resource "octopusdeploy_platform_hub_azure_container_registry_feed" "example" {
  name     = "Azure Container Registry (OK to Delete)"
  feed_uri = "https://example.azurecr.io"

  oidc_authentication = {
    client_id    = "00000000-0000-0000-0000-000000000000"
    tenant_id    = "00000000-0000-0000-0000-000000000000"
    audience     = "api://AzureADTokenExchange"
    subject_keys = ["space", "feed"]
  }
}
