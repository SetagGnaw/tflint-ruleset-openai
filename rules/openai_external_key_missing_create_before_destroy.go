package rules

import (
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// OpenAIExternalKeyMissingCreateBeforeDestroyRule checks for external keys
// that Terraform would delete before it creates their replacement.
type OpenAIExternalKeyMissingCreateBeforeDestroyRule struct {
	tflint.DefaultRule
}

// NewOpenAIExternalKeyMissingCreateBeforeDestroyRule returns a new rule.
func NewOpenAIExternalKeyMissingCreateBeforeDestroyRule() *OpenAIExternalKeyMissingCreateBeforeDestroyRule {
	return &OpenAIExternalKeyMissingCreateBeforeDestroyRule{}
}

// Name returns the rule name.
func (r *OpenAIExternalKeyMissingCreateBeforeDestroyRule) Name() string {
	return "openai_external_key_missing_create_before_destroy"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIExternalKeyMissingCreateBeforeDestroyRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAIExternalKeyMissingCreateBeforeDestroyRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *OpenAIExternalKeyMissingCreateBeforeDestroyRule) Link() string {
	return docsLink(r.Name())
}

// Check reports external keys without `create_before_destroy = true`.
func (r *OpenAIExternalKeyMissingCreateBeforeDestroyRule) Check(runner tflint.Runner) error {
	content, err := runner.GetResourceContent("openai_external_key", &hclext.BodySchema{
		Blocks: []hclext.BlockSchema{{
			Type: "lifecycle",
			Body: attributeSchema("create_before_destroy"),
		}},
	}, nil)
	if err != nil {
		return err
	}

	for _, key := range content.Blocks {
		if createsBeforeDestroy(key) {
			continue
		}
		if err := runner.EmitIssue(
			r,
			"Every change replaces this key, and Terraform deletes the old one first. That fails while a project uses it. Set `create_before_destroy = true` in a `lifecycle` block.",
			key.DefRange,
		); err != nil {
			return err
		}
	}
	return nil
}

func createsBeforeDestroy(resource *hclext.Block) bool {
	for _, lifecycle := range resource.Body.Blocks {
		if attr, ok := lifecycle.Body.Attributes["create_before_destroy"]; ok && isTrue(attr.Expr) {
			return true
		}
	}
	return false
}
