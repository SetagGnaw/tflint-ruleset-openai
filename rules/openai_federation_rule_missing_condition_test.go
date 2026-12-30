package rules

import "testing"

func TestOpenAIFederationRuleMissingCondition(t *testing.T) {
	const (
		matchers  = "`attribute_matchers` does not restrict the external identity."
		principal = "The rule does not restrict the external identity."
	)

	runCases(t, NewOpenAIFederationRuleMissingConditionRule(), []ruleCase{
		{
			name: "service account rules",
			content: `
resource "openai_workload_identity_federation_rule" "empty" {
  attribute_matchers = {}
}

resource "openai_workload_identity_federation_rule" "issuer" {
  attribute_matchers = { iss = "https://token.actions.githubusercontent.com", aud = "openai" }
}

resource "openai_tenant_workload_identity_federation_rule" "empty" {
  api_organization_target = {
    attribute_matchers = {}
  }
}`,
			want: []string{"2: " + matchers, "6: " + matchers, "11: " + matchers},
		},
		{
			name: "workspace principal rules",
			content: `
variable "condition" {
  default = "true"
}

resource "openai_workspace_workload_identity_federation_rule" "none" {
  audiences = ["https://openai.example.com/codex-ci"]
}

resource "openai_workspace_workload_identity_federation_rule" "no_effect" {
  external_subject = null
  claims           = { aud = "https://openai.example.com/codex-ci" }
  condition        = var.condition
}

resource "openai_tenant_workload_identity_federation_rule" "none" {
  workspace_target = { principal_id = "user_123" }
}`,
			want: []string{"5: " + principal, "9: " + principal, "16: " + principal},
		},
		{
			name: "one effective condition",
			content: `
resource "openai_workload_identity_federation_rule" "example" {
  attribute_matchers = { sub = "repo:example/ci:environment:production" }
}

resource "openai_workspace_workload_identity_federation_rule" "subject" {
  external_subject = "repo:example/ci:environment:production"
}

resource "openai_workspace_workload_identity_federation_rule" "claims" {
  claims    = { repository_id = "123456789" }
  condition = "true"
}

resource "openai_workspace_workload_identity_federation_rule" "condition" {
  condition = "claims.repository_id == '123456789'"
}

resource "openai_tenant_workload_identity_federation_rule" "workspace" {
  workspace_target = { external_subject = "repo:example/ci:environment:production" }
}

resource "openai_tenant_workload_identity_federation_rule" "organization" {
  api_organization_target = { attribute_matchers = { repository = "example/ci" } }
}`,
		},
		{
			name: "unknown values",
			content: `
variable "value" {}

resource "openai_workload_identity_federation_rule" "example" {
  attribute_matchers = var.value
}

resource "openai_workspace_workload_identity_federation_rule" "subject" {
  external_subject = var.value
}

resource "openai_workspace_workload_identity_federation_rule" "claims" {
  claims = var.value
}

resource "openai_workspace_workload_identity_federation_rule" "condition" {
  condition = var.value
}

resource "openai_tenant_workload_identity_federation_rule" "target" {
  workspace_target = var.value
}`,
		},
	})
}
