package rules

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// OpenAIProviderUnofficialSourceRule checks that the OpenAI provider comes
// from its official source address.
type OpenAIProviderUnofficialSourceRule struct {
	tflint.DefaultRule
}

// NewOpenAIProviderUnofficialSourceRule returns a new rule.
func NewOpenAIProviderUnofficialSourceRule() *OpenAIProviderUnofficialSourceRule {
	return &OpenAIProviderUnofficialSourceRule{}
}

// Name returns the rule name.
func (r *OpenAIProviderUnofficialSourceRule) Name() string {
	return "openai_provider_unofficial_source"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIProviderUnofficialSourceRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAIProviderUnofficialSourceRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *OpenAIProviderUnofficialSourceRule) Link() string {
	return docsLink(r.Name())
}

const officialSource = "openai/openai"

// officialAddresses lists the accepted sources. Another hostname is another
// registry, which could serve a different provider under the same name. Mirrors
// do not need an exception, because they keep the original source address.
var officialAddresses = []string{
	officialSource,
	"registry.terraform.io/" + officialSource,
	"registry.opentofu.org/" + officialSource,
}

// Check reports OpenAI providers in `required_providers` that have another source.
func (r *OpenAIProviderUnofficialSourceRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{{
			Type: "terraform",
			Body: &hclext.BodySchema{
				Blocks: []hclext.BlockSchema{{
					Type: "required_providers",
					Body: &hclext.BodySchema{Mode: hclext.SchemaJustAttributesMode},
				}},
			},
		}},
	}, nil)
	if err != nil {
		return err
	}

	for _, terraform := range content.Blocks {
		for _, requiredProviders := range terraform.Body.Blocks {
			for _, provider := range requiredProviders.Body.Attributes {
				if err := r.checkProvider(runner, provider); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (r *OpenAIProviderUnofficialSourceRule) checkProvider(runner tflint.Runner, provider *hclext.Attribute) error {
	if _, diags := hcl.ExprMap(provider.Expr); diags.HasErrors() {
		return nil
	}

	expr, ok := attribute(provider.Expr, "source")
	if !ok {
		if provider.Name != "openai" {
			return nil
		}
		return runner.EmitIssue(
			r,
			fmt.Sprintf("`openai` has no `source`, so Terraform looks for `hashicorp/openai`. The official source is `%s`.", officialSource),
			provider.Expr.Range(),
		)
	}

	source, ok := staticString(expr)
	if !ok {
		return nil
	}
	// A source is `[hostname/]namespace/type`, and is not case-sensitive.
	normalized := strings.ToLower(source)
	isOpenAI := provider.Name == "openai" || path.Base(normalized) == "openai"
	if !isOpenAI || slices.Contains(officialAddresses, normalized) {
		return nil
	}
	return runner.EmitIssue(
		r,
		fmt.Sprintf("`%s` is not the official OpenAI provider, and could read your OpenAI credentials. The official source is `%s`.", source, officialSource),
		expr.Range(),
	)
}
