package rules

import "testing"

func TestOpenAIHardcodedSecret(t *testing.T) {
	runCases(t, NewOpenAIHardcodedSecretRule(), []ruleCase{
		{
			name: "every credential",
			content: `
provider "openai" {
  admin_api_key           = "example-admin"
  api_key                 = "example-project"
  tenant_admin_api_key    = "example-tenant"
  workspace_admin_api_key = "example-workspace"
}`,
			want: []string{
				"2: `admin_api_key` is hardcoded. Set the `OPENAI_ADMIN_KEY` environment variable instead.",
				"3: `api_key` is hardcoded. Set the `OPENAI_API_KEY` environment variable instead.",
				"4: `tenant_admin_api_key` is hardcoded. Set the `OPENAI_TENANT_ADMIN_KEY` environment variable instead.",
				"5: `workspace_admin_api_key` is hardcoded. Set the `OPENAI_WORKSPACE_ADMIN_KEY` environment variable instead.",
			},
		},
		{
			name: "provider alias",
			content: `
provider "openai" {}

provider "openai" {
  alias   = "project"
  api_key = "example-key"
}`,
			want: []string{"5: `api_key` is hardcoded."},
		},
		{
			name:     "JSON syntax",
			filename: "main.tf.json",
			content: `
{
  "provider": {
    "openai": [
      {"api_key": "example-key"},
      {"alias": "variable", "api_key": "${var.key}"}
    ]
  }
}`,
			want: []string{"4: `api_key` is hardcoded."},
		},
		{
			name: "references, functions, and unset values",
			content: `
variable "key" {
  default = "example-key"
}

provider "openai" {
  admin_api_key           = var.key
  api_key                 = null
  tenant_admin_api_key    = file("key")
  workspace_admin_api_key = ""
}

provider "other" {
  api_key = "example-key"
}`,
		},
	})
}
