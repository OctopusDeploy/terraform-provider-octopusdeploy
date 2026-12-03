resource "octopusdeploy_platform_hub_helm_feed" "example" {
  name     = "Helm Charts (OK to Delete)"
  feed_uri = "https://charts.helm.sh/stable"
  username = "helm-username"
  password = "helm-password"
}
