resource "octopusdeploy_platform_hub_maven_feed" "example" {
  name                           = "Maven Central (OK to Delete)"
  feed_uri                       = "https://repo.maven.apache.org/maven2/"
  download_attempts              = 3
  download_retry_backoff_seconds = 15
}
