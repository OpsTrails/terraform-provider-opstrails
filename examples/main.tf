terraform {
  required_providers {
    opstrails = {
      source = "opstrails/opstrails"
    }
  }
}

provider "opstrails" {
  # api_key can also be set via OPSTRAILS_API_KEY env var
  api_key = var.opstrails_api_key
}

variable "opstrails_api_key" {
  type      = string
  sensitive = true
}

variable "app_version" {
  type    = string
  default = "v1.0.0"
}

resource "opstrails_event" "deploy" {
  type    = "deployment"
  source  = "//terraform/my-infra"
  subject = "production"
  version = var.app_version

  data = {
    description = "Terraform apply completed"
  }
}

output "event_id" {
  value = opstrails_event.deploy.event_id
}
