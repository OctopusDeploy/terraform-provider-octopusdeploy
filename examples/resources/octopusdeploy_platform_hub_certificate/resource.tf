resource "octopusdeploy_platform_hub_certificate" "example" {
  name             = "Development Certificate (OK to Delete)"
  notes            = "Managed by Terraform"
  certificate_data = filebase64("certificate.pfx")
  password         = "###########" # get from a secure store
}
