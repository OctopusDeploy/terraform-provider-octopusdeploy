resource "octopusdeploy_platform_hub_ssh_key_git_credential" "example" {
  name        = "GitHub SSH Key"
  description = "SSH key for production repositories"
  username    = "git"
  private_key = file("~/.ssh/id_ed25519")
  key_name    = "production-key"

  repository_restrictions = {
    enabled = true
    allowed_repositories = [
      "git@github.com:myorg/myrepo.git"
    ]
  }
}
