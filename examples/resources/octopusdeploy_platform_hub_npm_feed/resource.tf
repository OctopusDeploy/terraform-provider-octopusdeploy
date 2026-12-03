resource "octopusdeploy_platform_hub_npm_feed" "example" {
  name     = "npm (OK to Delete)"
  feed_uri = "https://registry.npmjs.org"
  username = "npm-username"
  password = "npm-password"
}
