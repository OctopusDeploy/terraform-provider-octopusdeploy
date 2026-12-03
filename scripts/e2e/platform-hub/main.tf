# End-to-end Platform Hub configuration. run.sh builds the provider from this repository and points Terraform at it
# with dev_overrides, so `octopusdeploy/octopusdeploy` resolves to the local build.
terraform {
  required_version = ">= 1.5"
  # run.sh keeps the state, the provider build and other run files in .work (ignored by Git).
  backend "local" {
    path = ".work/terraform.tfstate"
  }
  required_providers {
    octopusdeploy = {
      source = "octopusdeploy/octopusdeploy"
    }
  }
}

provider "octopusdeploy" {
  address = var.octopus_url
  api_key = var.octopus_api_key
}

locals {
  # Names carry the run ID so a re-run against a kept stack does not collide with leftovers.
  prefix = "e2e-${var.run_id}"
  # Policy slugs allow only letters, digits and underscores.
  policy_slug = "e2e_${replace(var.run_id, "-", "_")}"
  git_ref     = "main"
}
