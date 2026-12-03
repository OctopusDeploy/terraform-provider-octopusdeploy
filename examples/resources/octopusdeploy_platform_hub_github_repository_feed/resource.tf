resource "octopusdeploy_platform_hub_github_repository_feed" "example" {
  name                           = "GitHub (OK to Delete)"
  feed_uri                       = "https://api.github.com"
  username                       = "github-username"
  password                       = "github-personal-access-token"
  download_attempts              = 3
  download_retry_backoff_seconds = 15
}
