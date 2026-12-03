resource "octopusdeploy_platform_hub_nuget_feed" "example" {
  name             = "NuGet (OK to Delete)"
  feed_uri         = "https://api.nuget.org/v3/index.json"
  is_enhanced_mode = true
  username         = "nuget-username"
  password         = "nuget-password"
}
