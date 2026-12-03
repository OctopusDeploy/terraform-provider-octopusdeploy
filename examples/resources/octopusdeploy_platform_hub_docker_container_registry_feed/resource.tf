resource "octopusdeploy_platform_hub_docker_container_registry_feed" "example" {
  name                           = "Docker Hub (OK to Delete)"
  feed_uri                       = "https://index.docker.io"
  registry_path                  = "library"
  username                       = "docker-username"
  password                       = "docker-password"
  download_attempts              = 3
  download_retry_backoff_seconds = 15
}
