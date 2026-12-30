package rules

import "testing"

func TestOpenAICredentialInPlan(t *testing.T) {
	runCases(t, NewOpenAICredentialInPlanRule(), []ruleCase{
		{
			name: "variables that are not ephemeral",
			content: `
variable "admin_key" {
  sensitive = true
}

variable "keys" {
  ephemeral = false
}

provider "openai" {
  admin_api_key = var.admin_key
  api_key       = trimspace(var.keys.project)
}`,
			want: []string{
				"10: `admin_api_key` uses `var.admin_key`, which Terraform saves in plan files. Set the `OPENAI_ADMIN_KEY`",
				"11: `api_key` uses `var.keys`, which Terraform saves in plan files. Set the `OPENAI_API_KEY`",
			},
		},
		{
			name:     "JSON syntax",
			filename: "main.tf.json",
			content: `
{
  "variable": {
    "saved": {"sensitive": true},
    "ephemeral": {"ephemeral": true}
  },
  "provider": {
    "openai": {
      "admin_api_key": "${var.saved}",
      "api_key": "${var.ephemeral}"
    }
  }
}`,
			want: []string{"8: `admin_api_key` uses `var.saved`"},
		},
		{
			name: "ephemeral variables and other values",
			content: `
variable "key" {
  sensitive = true
  ephemeral = true
}

variable "url" {}

provider "openai" {
  admin_api_key        = var.key
  api_key              = local.key
  tenant_admin_api_key = "example-key"
  base_url             = var.url
}

provider "openai" {
  alias   = "undeclared"
  api_key = var.undeclared
}

provider "other" {
  api_key = var.url
}`,
		},
	})
}
