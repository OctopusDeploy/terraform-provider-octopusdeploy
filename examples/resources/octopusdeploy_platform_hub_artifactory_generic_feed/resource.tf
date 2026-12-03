resource "octopusdeploy_platform_hub_artifactory_generic_feed" "example" {
  name         = "Artifactory Generic (OK to Delete)"
  feed_uri     = "https://example.jfrog.io"
  repository   = "generic-local"
  layout_regex = "(?<id>[^/]+)/(?<version>[^/]+)"
  username     = "artifactory-username"
  password     = "artifactory-password"
}
