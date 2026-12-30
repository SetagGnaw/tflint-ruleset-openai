package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// OpenAIUnrestrictedBaseURLRule checks for API endpoints that come from a variable
// without validation.
type OpenAIUnrestrictedBaseURLRule struct {
	tflint.DefaultRule
}

// NewOpenAIUnrestrictedBaseURLRule returns a new rule.
func NewOpenAIUnrestrictedBaseURLRule() *OpenAIUnrestrictedBaseURLRule {
	return &OpenAIUnrestrictedBaseURLRule{}
}

// Name returns the rule name.
func (r *OpenAIUnrestrictedBaseURLRule) Name() string {
	return "openai_unrestricted_base_url"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIUnrestrictedBaseURLRule) Enabled() bool {
	return false
}

// Severity returns the rule severity.
func (r *OpenAIUnrestrictedBaseURLRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *OpenAIUnrestrictedBaseURLRule) Link() string {
	return docsLink(r.Name())
}

// Check reports base URLs that use a variable without a `validation` block.
func (r *OpenAIUnrestrictedBaseURLRule) Check(runner tflint.Runner) error {
	attributes, err := providerAttributes(runner, "base_url", "tenant_base_url", "workspace_base_url")
	if err != nil || len(attributes) == 0 {
		return err
	}
	declared, err := variables(runner)
	if err != nil {
		return err
	}

	for _, attr := range attributes {
		for _, name := range variableReferences(attr.Expr) {
			if v, ok := declared[name]; !ok || v.validated {
				continue
			}
			if err := runner.EmitIssue(
				r,
				fmt.Sprintf("`%s` uses `var.%s`, which has no `validation` block. Whoever sets it chooses where the provider sends your OpenAI credentials.", attr.Name, name),
				attr.Expr.Range(),
			); err != nil {
				return err
			}
		}
	}
	return nil
}
