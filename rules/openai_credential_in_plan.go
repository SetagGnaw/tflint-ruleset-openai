package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// OpenAICredentialInPlanRule checks for credentials that Terraform saves in plan
// files, because they come from a variable that is not ephemeral.
type OpenAICredentialInPlanRule struct {
	tflint.DefaultRule
}

// NewOpenAICredentialInPlanRule returns a new rule.
func NewOpenAICredentialInPlanRule() *OpenAICredentialInPlanRule {
	return &OpenAICredentialInPlanRule{}
}

// Name returns the rule name.
func (r *OpenAICredentialInPlanRule) Name() string {
	return "openai_credential_in_plan"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAICredentialInPlanRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAICredentialInPlanRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *OpenAICredentialInPlanRule) Link() string {
	return docsLink(r.Name())
}

// Check reports credentials that use a variable without `ephemeral = true`.
func (r *OpenAICredentialInPlanRule) Check(runner tflint.Runner) error {
	attributes, err := providerAttributes(runner, credentialNames...)
	if err != nil || len(attributes) == 0 {
		return err
	}
	declared, err := variables(runner)
	if err != nil {
		return err
	}

	for _, attr := range attributes {
		for _, name := range variableReferences(attr.Expr) {
			if v, ok := declared[name]; !ok || v.ephemeral {
				continue
			}
			if err := runner.EmitIssue(
				r,
				fmt.Sprintf("`%s` uses `var.%s`, which Terraform saves in plan files. Set the `%s` environment variable instead, or declare the variable with `ephemeral = true`.", attr.Name, name, credentialVariables[attr.Name]),
				attr.Expr.Range(),
			); err != nil {
				return err
			}
		}
	}
	return nil
}
