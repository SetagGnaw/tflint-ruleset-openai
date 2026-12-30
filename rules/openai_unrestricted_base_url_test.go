package rules

import "testing"

func TestOpenAIUnrestrictedBaseURL(t *testing.T) {
	runCases(t, NewOpenAIUnrestrictedBaseURLRule(), []ruleCase{
		{
			name: "variables without validation",
			content: `
variable "url" {
  default = "https://api.openai.com/v1"
}

provider "openai" {
  base_url           = var.url
  tenant_base_url    = "https://${var.url}/v1"
  workspace_base_url = var.url
}`,
			want: []string{
				"6: `base_url` uses `var.url`, which has no `validation` block.",
				"7: `tenant_base_url` uses `var.url`, which has no `validation` block.",
				"8: `workspace_base_url` uses `var.url`, which has no `validation` block.",
			},
		},
		{
			name: "validated variables and fixed values",
			content: `
variable "url" {
  validation {
    condition     = contains(["https://gateway.example.com/v1"], var.url)
    error_message = "Use an approved gateway."
  }
}

provider "openai" {
  base_url           = var.url
  tenant_base_url    = "https://gateway.example.com/v1"
  workspace_base_url = local.url
}

provider "openai" {
  alias    = "undeclared"
  base_url = var.undeclared
}`,
		},
	})
}
