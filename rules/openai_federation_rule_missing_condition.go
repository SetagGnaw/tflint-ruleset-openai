package rules

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// OpenAIFederationRuleMissingConditionRule checks for workload identity
// federation rules that do not restrict which identities can use them.
type OpenAIFederationRuleMissingConditionRule struct {
	tflint.DefaultRule
}

// NewOpenAIFederationRuleMissingConditionRule returns a new rule.
func NewOpenAIFederationRuleMissingConditionRule() *OpenAIFederationRuleMissingConditionRule {
	return &OpenAIFederationRuleMissingConditionRule{}
}

// Name returns the rule name.
func (r *OpenAIFederationRuleMissingConditionRule) Name() string {
	return "openai_federation_rule_missing_condition"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIFederationRuleMissingConditionRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAIFederationRuleMissingConditionRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *OpenAIFederationRuleMissingConditionRule) Link() string {
	return docsLink(r.Name())
}

// Check reports federation rules without an effective condition.
func (r *OpenAIFederationRuleMissingConditionRule) Check(runner tflint.Runner) error {
	if err := r.checkOrganizationRules(runner); err != nil {
		return err
	}
	if err := r.checkWorkspaceRules(runner); err != nil {
		return err
	}
	return r.checkTenantRules(runner)
}

func (r *OpenAIFederationRuleMissingConditionRule) checkOrganizationRules(runner tflint.Runner) error {
	blocks, err := resources(runner, "openai_workload_identity_federation_rule", "attribute_matchers")
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if matchers, ok := blockAttribute(block, "attribute_matchers"); ok {
			if err := r.checkMatchers(runner, matchers); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *OpenAIFederationRuleMissingConditionRule) checkWorkspaceRules(runner tflint.Runner) error {
	blocks, err := resources(runner, "openai_workspace_workload_identity_federation_rule", "external_subject", "claims", "condition")
	if err != nil {
		return err
	}
	for _, block := range blocks {
		lookup := func(name string) (hcl.Expression, bool) { return blockAttribute(block, name) }
		if err := r.checkPrincipal(runner, lookup, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

func (r *OpenAIFederationRuleMissingConditionRule) checkTenantRules(runner tflint.Runner) error {
	blocks, err := resources(runner, "openai_tenant_workload_identity_federation_rule", "api_organization_target", "workspace_target")
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if target, ok := blockAttribute(block, "api_organization_target"); ok {
			if matchers, ok := attribute(target, "attribute_matchers"); ok {
				if err := r.checkMatchers(runner, matchers); err != nil {
					return err
				}
			}
		}

		target, ok := blockAttribute(block, "workspace_target")
		if !ok {
			continue
		}
		// The keys cannot be read if the object is not written out, as in `workspace_target = var.target`.
		if _, diags := hcl.ExprMap(target); diags.HasErrors() {
			continue
		}
		lookup := func(name string) (hcl.Expression, bool) { return attribute(target, name) }
		if err := r.checkPrincipal(runner, lookup, target.Range()); err != nil {
			return err
		}
	}
	return nil
}

// checkMatchers checks a rule for a service account, which has `attribute_matchers`.
func (r *OpenAIFederationRuleMissingConditionRule) checkMatchers(runner tflint.Runner, matchers hcl.Expression) error {
	if restrictsClaims(matchers) {
		return nil
	}
	return runner.EmitIssue(
		r,
		"`attribute_matchers` does not restrict the external identity. Match an attribute other than `iss` and `aud`, such as `sub`.",
		matchers.Range(),
	)
}

// checkPrincipal checks a rule for a workspace principal, which has
// `external_subject`, `claims`, and `condition`. A condition whose value is not
// known counts as effective.
func (r *OpenAIFederationRuleMissingConditionRule) checkPrincipal(runner tflint.Runner, lookup func(string) (hcl.Expression, bool), location hcl.Range) error {
	if _, ok := lookup("external_subject"); ok {
		return nil
	}
	if claims, ok := lookup("claims"); ok && restrictsClaims(claims) {
		return nil
	}
	if condition, ok := lookup("condition"); ok {
		value, known, err := knownValue(runner, condition, cty.String)
		if err != nil {
			return err
		}
		if !known || strings.TrimSpace(value.AsString()) != "true" {
			return nil
		}
	}
	return runner.EmitIssue(
		r,
		"The rule does not restrict the external identity. Set `external_subject`, `claims` to more than `iss` and `aud`, or `condition` to an expression that is not always true.",
		location,
	)
}

// restrictsClaims reports whether an object has any key other than `iss` and
// `aud`, which can be the same for every workload that uses the issuer.
func restrictsClaims(claims hcl.Expression) bool {
	pairs, diags := hcl.ExprMap(claims)
	if diags.HasErrors() {
		return true
	}
	for _, pair := range pairs {
		if key, ok := staticString(pair.Key); !ok || (key != "iss" && key != "aud") {
			return true
		}
	}
	return false
}
