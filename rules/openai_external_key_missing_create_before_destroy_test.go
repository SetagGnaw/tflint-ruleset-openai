package rules

import "testing"

func TestOpenAIExternalKeyMissingCreateBeforeDestroy(t *testing.T) {
	const message = "Every change replaces this key, and Terraform deletes the old one first."

	runCases(t, NewOpenAIExternalKeyMissingCreateBeforeDestroyRule(), []ruleCase{
		{
			name: "not set, or false",
			content: `
resource "openai_external_key" "none" {
  name = "example"
}

resource "openai_external_key" "other" {
  lifecycle {
    prevent_destroy = true
  }
}

resource "openai_external_key" "disabled" {
  lifecycle {
    create_before_destroy = false
  }
}`,
			want: []string{"1: " + message, "5: " + message, "11: " + message},
		},
		{
			name: "set, and other resources",
			content: `
resource "openai_external_key" "example" {
  lifecycle {
    create_before_destroy = true
  }
}

resource "openai_project" "example" {
  name = "example"
}`,
		},
		{
			name:     "JSON syntax",
			filename: "main.tf.json",
			content: `
{
  "resource": {
    "openai_external_key": {
      "example": {"lifecycle": {"create_before_destroy": true}}
    }
  }
}`,
		},
	})
}
