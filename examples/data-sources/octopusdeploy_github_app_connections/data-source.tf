# Lists the GitHub App connections in a space, which are created in the Octopus UI.
data "octopusdeploy_github_app_connections" "example" {
  space_id = "Spaces-1"
}

output "github_connection_ids" {
  value = [for connection in data.octopusdeploy_github_app_connections.example.connections : connection.id if connection.status == "Connected"]
}
