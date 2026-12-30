package rules

import (
	"fmt"
	"slices"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// OpenAIHealthAlertRuleInvalidArgumentRule checks the arguments of health alert
// rules that depend on the condition type or have a fixed range.
type OpenAIHealthAlertRuleInvalidArgumentRule struct {
	tflint.DefaultRule
}

// NewOpenAIHealthAlertRuleInvalidArgumentRule returns a new rule.
func NewOpenAIHealthAlertRuleInvalidArgumentRule() *OpenAIHealthAlertRuleInvalidArgumentRule {
	return &OpenAIHealthAlertRuleInvalidArgumentRule{}
}

// Name returns the rule name.
func (r *OpenAIHealthAlertRuleInvalidArgumentRule) Name() string {
	return "openai_health_alert_rule_invalid_argument"
}

// Enabled returns whether the rule is enabled by default.
func (r *OpenAIHealthAlertRuleInvalidArgumentRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *OpenAIHealthAlertRuleInvalidArgumentRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *OpenAIHealthAlertRuleInvalidArgumentRule) Link() string {
	return docsLink(r.Name())
}

// requiredArguments maps each condition type to the arguments that it needs.
var requiredArguments = map[string][]string{
	"error_rate":                 {"threshold", "window_seconds"},
	"prompt_cache_hit_rate":      {"threshold"},
	"rate_limit_utilization":     {"metric"},
	"service_tier_fallback_rate": {"threshold"},
}

// windowSeconds are the evaluation windows that the API accepts.
var windowSeconds = []int64{300, 900, 1800}

// Check reports health alert rules that the API refuses.
func (r *OpenAIHealthAlertRuleInvalidArgumentRule) Check(runner tflint.Runner) error {
	for _, resourceType := range []string{"openai_organization_health_alert_rule", "openai_project_health_alert_rule"} {
		blocks, err := resources(runner, resourceType, "condition_type", "metric", "threshold", "window_seconds")
		if err != nil {
			return err
		}
		for _, block := range blocks {
			if err := r.checkRequired(runner, block); err != nil {
				return err
			}
			if err := r.checkThreshold(runner, block); err != nil {
				return err
			}
			if err := r.checkWindow(runner, block); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *OpenAIHealthAlertRuleInvalidArgumentRule) checkRequired(runner tflint.Runner, block *hclext.Block) error {
	expr, ok := blockAttribute(block, "condition_type")
	if !ok {
		return nil
	}
	conditionType, known, err := knownValue(runner, expr, cty.String)
	if err != nil || !known {
		return err
	}

	for _, name := range requiredArguments[conditionType.AsString()] {
		if _, ok := blockAttribute(block, name); ok {
			continue
		}
		if err := runner.EmitIssue(
			r,
			fmt.Sprintf("A rule for `%s` needs `%s`.", conditionType.AsString(), name),
			expr.Range(),
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *OpenAIHealthAlertRuleInvalidArgumentRule) checkThreshold(runner tflint.Runner, block *hclext.Block) error {
	expr, ok := blockAttribute(block, "threshold")
	if !ok {
		return nil
	}
	threshold, known, err := knownValue(runner, expr, cty.Number)
	if err != nil || !known {
		return err
	}
	if value, _ := threshold.AsBigFloat().Float64(); value >= 0 && value <= 1 {
		return nil
	}
	return runner.EmitIssue(r, "`threshold` must be a fraction from 0 to 1. For example, 5% is `0.05`.", expr.Range())
}

func (r *OpenAIHealthAlertRuleInvalidArgumentRule) checkWindow(runner tflint.Runner, block *hclext.Block) error {
	expr, ok := blockAttribute(block, "window_seconds")
	if !ok {
		return nil
	}
	window, known, err := knownValue(runner, expr, cty.Number)
	if err != nil || !known {
		return err
	}
	if value, _ := window.AsBigFloat().Int64(); slices.Contains(windowSeconds, value) {
		return nil
	}
	return runner.EmitIssue(r, "`window_seconds` must be 300, 900, or 1800.", expr.Range())
}
