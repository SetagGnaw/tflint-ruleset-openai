# openai_health_alert_rule_invalid_argument

Reports health alert rules with missing arguments or values out of range.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
resource "openai_project_health_alert_rule" "errors" {
  project_id     = openai_project.example.project_id
  name           = "API errors"
  condition_type = "error_rate"
  threshold      = 5
}
```

```text
Error: A rule for `error_rate` needs `window_seconds`. (openai_health_alert_rule_invalid_argument)
Error: `threshold` must be a fraction from 0 to 1. For example, 5% is `0.05`. (openai_health_alert_rule_invalid_argument)
```

The rule checks `openai_organization_health_alert_rule` and
`openai_project_health_alert_rule`.

## Why

The API needs different arguments for each condition type. `terraform validate`
does not check them, so the mistake appears only when you apply.

| `condition_type` | Required arguments |
| --- | --- |
| `error_rate` | `threshold`, `window_seconds` |
| `prompt_cache_hit_rate` | `threshold` |
| `rate_limit_utilization` | `metric` |
| `service_tier_fallback_rate` | `threshold` |

It also does not check these values:

- `threshold` is a fraction from 0 to 1.
- `window_seconds` is 300, 900, or 1800.

## How to fix

```hcl
resource "openai_project_health_alert_rule" "errors" {
  project_id     = openai_project.example.project_id
  name           = "API errors"
  condition_type = "error_rate"
  threshold      = 0.05
  window_seconds = 300
}
```

See [`openai_project_health_alert_rule`](https://registry.terraform.io/providers/openai/openai/latest/docs/resources/project_health_alert_rule)
and [`openai_organization_health_alert_rule`](https://registry.terraform.io/providers/openai/openai/latest/docs/resources/organization_health_alert_rule).
