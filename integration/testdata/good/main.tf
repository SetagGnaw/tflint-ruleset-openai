terraform {
  required_providers {
    openai = {
      source  = "openai/openai"
      version = "~> 2.5"
    }
  }
}

variable "project_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "base_url" {
  type = string

  validation {
    condition     = contains(["https://gateway.example.com/v1"], var.base_url)
    error_message = "Use an approved gateway."
  }
}

variable "subject" {
  type      = string
  sensitive = true
}

variable "threshold" {
  type      = number
  default   = 0.05
  sensitive = true
}

provider "openai" {
  api_key  = var.project_key
  base_url = var.base_url
}

resource "openai_external_key" "example" {
  name        = "example"
  kms_arn     = "arn:aws:kms:us-east-1:123456789012:key/example"
  role_arn    = "arn:aws:iam::123456789012:role/example"
  external_id = "org-example"

  lifecycle {
    create_before_destroy = true
  }
}

resource "openai_project" "example" {
  name            = "example"
  external_key_id = openai_external_key.example.external_key_id
}

resource "openai_workload_identity_federation_rule" "example" {
  workload_identity_provider_id = "idp_example"
  project_id                    = openai_project.example.project_id
  service_account_id            = "user-example"
  attribute_matchers            = { sub = var.subject }
}

resource "openai_workspace_workload_identity_federation_rule" "example" {
  workspace_id                  = "00000000-0000-0000-0000-000000000000"
  workload_identity_provider_id = "idp_example"
  principal_id                  = "user-example"
  condition                     = openai_project.example.name
}

resource "openai_tenant_workload_identity_federation_rule" "example" {
  workload_identity_provider_id = "idp_example"
  workspace_target = {
    workspace_id     = "00000000-0000-0000-0000-000000000000"
    principal_id     = "user-example"
    external_subject = var.subject
  }
}

resource "openai_project_health_alert_rule" "example" {
  project_id     = openai_project.example.project_id
  name           = "example"
  condition_type = "error_rate"
  threshold      = var.threshold
  window_seconds = 300
}

resource "openai_project_role" "example" {
  project_id  = openai_project.example.project_id
  role_name   = "example"
  permissions = ["api.project.read"]
}

resource "openai_project_user_role" "custom" {
  project_id = openai_project.example.project_id
  user_id    = "user-example"
  role_id    = openai_project_role.example.role_id
}

resource "openai_project_user_role" "built_in" {
  project_id = openai_project.example.project_id
  user_id    = "user-example"
  role_id    = "role-api-project-member"
}
