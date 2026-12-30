package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// OpenAIHardcodedSecretRule checks for credentials written as plain text in the
// provider block.
type OpenAIHardcodedSecretRule struct {
	tflint.DefaultRule
}

// NewOpenAIHardcodedSecretRule returns a new rule.
func NewOpenAIHardcodedSecretRule() *OpenAIHardcodedSecretRule {
	return &OpenAIHardcodedSecretRule{}
}

// Name returns the rule name.
func (r *OpenAIHardcodedSecretRule) Name() string {
	return "openai_hardcoded_secret"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIHardcodedSecretRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAIHardcodedSecretRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *OpenAIHardcodedSecretRule) Link() string {
	return docsLink(r.Name())
}

// Check reports credentials that are string literals.
func (r *OpenAIHardcodedSecretRule) Check(runner tflint.Runner) error {
	attributes, err := providerAttributes(runner, credentialNames...)
	if err != nil {
		return err
	}

	for _, attr := range attributes {
		if value, ok := staticString(attr.Expr); !ok || value == "" {
			continue
		}
		if err := runner.EmitIssue(
			r,
			fmt.Sprintf("`%s` is hardcoded. Set the `%s` environment variable instead.", attr.Name, credentialVariables[attr.Name]),
			attr.Expr.Range(),
		); err != nil {
			return err
		}
	}
	return nil
}
