package rules

import "testing"

func TestOpenAIProjectRoleNameAsID(t *testing.T) {
	runCases(t, NewOpenAIProjectRoleNameAsIDRule(), []ruleCase{
		{
			name: "role names",
			content: `
variable "role" {
  default = "viewer"
}

resource "openai_project_group" "example" {
  role = "member"
}

resource "openai_project_group_role" "example" {
  role_id = "owner"
}

resource "openai_project_user_role" "example" {
  role_id = var.role
}`,
			want: []string{
				"6: `role` takes a role ID, but `member` is a role name. Use `role-api-project-member`.",
				"10: `role_id` takes a role ID, but `owner` is a role name. Use `role-api-project-owner`.",
				"14: `role_id` takes a role ID, but `viewer` is a role name. Use `role-api-project-viewer`.",
			},
		},
		{
			name: "role IDs, unknown values, and arguments that take a name",
			content: `
variable "role" {}

resource "openai_project_group" "example" {
  role = "role-api-project-member"
}

resource "openai_project_group_role" "example" {
  role_id = "role_123"
}

resource "openai_project_user_role" "example" {
  role_id = var.role
}

resource "openai_project_user" "example" {
  role = "member"
}`,
		},
	})
}
