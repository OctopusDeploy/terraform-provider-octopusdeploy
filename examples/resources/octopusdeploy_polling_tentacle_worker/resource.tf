resource "octopusdeploy_polling_subscription_id" "example" {}

resource "octopusdeploy_tentacle_certificate" "example" {}

resource "octopusdeploy_polling_tentacle_worker" "minimum" {
  name              = "polling_worker"
  machine_policy_id = "MachinePolicies-1"
  worker_pool_ids   = ["WorkerPools-1"]
  uri               = octopusdeploy_polling_subscription_id.example.polling_uri
  thumbprint        = octopusdeploy_tentacle_certificate.example.thumbprint
}

resource "octopusdeploy_polling_tentacle_worker" "optionals" {
  name              = "optional_polling_worker"
  machine_policy_id = "MachinePolicies-1"
  worker_pool_ids   = ["WorkerPools-1", "WorkerPools-2"]
  uri               = "poll://abcdef0123456789/"
  thumbprint        = "96203ED84246201C26A2F4360D7CBC36AC1D232D"
  is_disabled       = true
  upgrade_locked    = true
}
