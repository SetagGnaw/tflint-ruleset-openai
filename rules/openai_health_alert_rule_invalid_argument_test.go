package rules

import "testing"

func TestOpenAIHealthAlertRuleInvalidArgument(t *testing.T) {
	runCases(t, NewOpenAIHealthAlertRuleInvalidArgumentRule(), []ruleCase{
		{
			name: "missing arguments",
			content: `
resource "openai_organization_health_alert_rule" "errors" {
  condition_type = "error_rate"
  threshold      = 0.05
}

resource "openai_project_health_alert_rule" "cache" {
  condition_type = "prompt_cache_hit_rate"
}

resource "openai_project_health_alert_rule" "limits" {
  condition_type = "rate_limit_utilization"
  metric         = null
}

resource "openai_project_health_alert_rule" "fallback" {
  condition_type = "service_tier_fallback_rate"
}`,
			want: []string{
				"2: A rule for `error_rate` needs `window_seconds`.",
				"7: A rule for `prompt_cache_hit_rate` needs `threshold`.",
				"11: A rule for `rate_limit_utilization` needs `metric`.",
				"16: A rule for `service_tier_fallback_rate` needs `threshold`.",
			},
		},
		{
			name: "values out of range",
			content: `
variable "percent" {
  default = 5
}

resource "openai_project_health_alert_rule" "high" {
  condition_type = "error_rate"
  threshold      = var.percent
  window_seconds = 60
}

resource "openai_project_health_alert_rule" "negative" {
  condition_type = "prompt_cache_hit_rate"
  threshold      = -0.1
}`,
			want: []string{
				"7: `threshold` must be a fraction from 0 to 1.",
				"8: `window_seconds` must be 300, 900, or 1800.",
				"13: `threshold` must be a fraction from 0 to 1.",
			},
		},
		{
			name: "valid rules and unknown values",
			content: `
variable "value" {}

resource "openai_organization_health_alert_rule" "errors" {
  condition_type = "error_rate"
  threshold      = 0.05
  window_seconds = 300
}

resource "openai_project_health_alert_rule" "limits" {
  condition_type = "rate_limit_utilization"
  metric         = "rpm"
}

resource "openai_project_health_alert_rule" "bounds" {
  condition_type = "prompt_cache_hit_rate"
  threshold      = 1
}

resource "openai_project_health_alert_rule" "unknown" {
  condition_type = "error_rate"
  threshold      = var.value
  window_seconds = var.value
}

resource "openai_project_health_alert_rule" "unknown_type" {
  condition_type = var.value
}`,
		},
	})
}
