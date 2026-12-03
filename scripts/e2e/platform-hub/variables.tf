variable "octopus_url" {
  type        = string
  description = "The Octopus Server the configuration targets."
}

variable "octopus_api_key" {
  type        = string
  sensitive   = true
  description = "An API key of an administrator of the Octopus Server."
}

variable "run_id" {
  type        = string
  description = "A short lowercase ID that makes the names of this run unique."
}

variable "git_url" {
  type        = string
  default     = "http://gitea:3000/octopus/platform-hub.git"
  description = "The Platform Hub repository, as Octopus reaches it."
}

variable "git_username" {
  type    = string
  default = "octopus"
}

variable "git_password" {
  type      = string
  sensitive = true
  default   = "Password01!"
}

variable "certificate_pfx_base64" {
  type        = string
  sensitive   = true
  description = "A base64 encoded PFX file for the Platform Hub certificate (run.sh generates a self-signed one)."
}

variable "certificate_password" {
  type      = string
  sensitive = true
}

# The values below are what stage 4 of run.sh changes, to check that an update applies and leaves no drift.

variable "project_greeting" {
  type        = string
  default     = "hello from the project"
  description = "A project variable the ordinary project passes to the process template."
}

variable "template_description_suffix" {
  type        = string
  default     = ""
  description = "Appended to the descriptions of the process and project templates."
}
