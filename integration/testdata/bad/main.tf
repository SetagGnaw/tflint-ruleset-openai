terraform {
  required_providers {
    openai = {
      source = "example/openai"
    }
  }
}

variable "project_key" {
  type      = string
  sensitive = true
}

variable "base_url" {
  type = string
}

provider "openai" {
  admin_api_key = "example-key"
  api_key       = var.project_key
  base_url      = var.base_url
}

resource "openai_external_key" "example" {
  name        = "example"
  kms_arn     = "arn:aws:kms:us-east-1:123456789012:key/example"
  role_arn    = "arn:aws:iam::123456789012:role/example"
  external_id = "org-example"
}

resource "openai_workload_identity_federation_rule" "no_condition" {
  workload_identity_provider_id = "idp_example"
  project_id                    = "proj_example"
  service_account_id            = "user-example"
  attribute_matchers            = { iss = "https://token.actions.githubusercontent.com" }
}

resource "openai_workspace_workload_identity_federation_rule" "no_condition" {
  workspace_id                  = "00000000-0000-0000-0000-000000000000"
  workload_identity_provider_id = "idp_example"
  principal_id                  = "user-example"
  audiences                     = ["https://openai.example.com/codex-ci"]
  condition                     = "true"
}

resource "openai_tenant_workload_identity_federation_rule" "no_condition" {
  workload_identity_provider_id = "idp_example"
  workspace_target = {
    workspace_id = "00000000-0000-0000-0000-000000000000"
    principal_id = "user-example"
  }
}

resource "openai_project_health_alert_rule" "invalid" {
  project_id     = "proj_example"
  name           = "invalid"
  condition_type = "error_rate"
  threshold      = 5
}

resource "openai_project_user_role" "name" {
  project_id = "proj_example"
  user_id    = "user-example"
  role_id    = "member"
}
