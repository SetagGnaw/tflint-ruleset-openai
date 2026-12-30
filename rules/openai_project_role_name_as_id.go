package rules

import (
	"fmt"
	"slices"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// OpenAIProjectRoleNameAsIDRule checks for built-in project roles that are written
// as a name instead of an ID.
type OpenAIProjectRoleNameAsIDRule struct {
	tflint.DefaultRule
}

// NewOpenAIProjectRoleNameAsIDRule returns a new rule.
func NewOpenAIProjectRoleNameAsIDRule() *OpenAIProjectRoleNameAsIDRule {
	return &OpenAIProjectRoleNameAsIDRule{}
}

// Name returns the rule name.
func (r *OpenAIProjectRoleNameAsIDRule) Name() string {
	return "openai_project_role_name_as_id"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIProjectRoleNameAsIDRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAIProjectRoleNameAsIDRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *OpenAIProjectRoleNameAsIDRule) Link() string {
	return docsLink(r.Name())
}

// roleArguments lists the arguments that take the ID of a project role.
// `openai_project_user` is not listed because its `role` takes a name.
var roleArguments = []struct {
	resourceType string
	name         string
}{
	{"openai_project_group", "role"},
	{"openai_project_group_role", "role_id"},
	{"openai_project_user_role", "role_id"},
}

// builtInRoles are the names of the roles that every project has. The ID of
// each one is the name after `role-api-project-`.
var builtInRoles = []string{"member", "owner", "viewer"}

// Check reports role IDs that are the name of a built-in role.
func (r *OpenAIProjectRoleNameAsIDRule) Check(runner tflint.Runner) error {
	for _, argument := range roleArguments {
		blocks, err := resources(runner, argument.resourceType, argument.name)
		if err != nil {
			return err
		}
		for _, block := range blocks {
			expr, ok := blockAttribute(block, argument.name)
			if !ok {
				continue
			}
			role, known, err := knownValue(runner, expr, cty.String)
			if err != nil {
				return err
			}
			if !known || !slices.Contains(builtInRoles, role.AsString()) {
				continue
			}
			if err := runner.EmitIssue(
				r,
				fmt.Sprintf("`%s` takes a role ID, but `%s` is a role name. Use `role-api-project-%[2]s`.", argument.name, role.AsString()),
				expr.Range(),
			); err != nil {
				return err
			}
		}
	}
	return nil
}
