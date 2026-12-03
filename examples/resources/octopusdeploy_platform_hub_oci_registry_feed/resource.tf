resource "octopusdeploy_platform_hub_oci_registry_feed" "example" {
  name     = "OCI Registry (OK to Delete)"
  feed_uri = "oci://registry-1.docker.io"
  username = "oci-username"
  password = "oci-password"
}
