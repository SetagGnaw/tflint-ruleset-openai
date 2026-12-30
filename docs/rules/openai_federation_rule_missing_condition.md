# openai_federation_rule_missing_condition

Reports workload identity federation rules that do not restrict which external
identities can use them.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
resource "openai_workspace_workload_identity_federation_rule" "deploy" {
  workspace_id                  = var.workspace_id
  workload_identity_provider_id = openai_workspace_workload_identity_provider.github.id
  principal_id                  = var.principal_id
  audiences                     = ["https://openai.example.com/codex-ci"]
}
```

```text
Error: The rule does not restrict the external identity. Set `external_subject`, `claims` to more than `iss` and `aud`, or `condition` to an expression that is not always true. (openai_federation_rule_missing_condition)
```

The rule checks:

- `attribute_matchers` of `openai_workload_identity_federation_rule`
- `external_subject`, `claims`, and `condition` of
  `openai_workspace_workload_identity_federation_rule`
- The same arguments in the targets of
  `openai_tenant_workload_identity_federation_rule`

## Why

A shared issuer, such as GitHub Actions, signs tokens for everyone who uses it.
A rule needs at least one condition that identifies your own workload.

These do not count:

- `audiences` on its own
- An empty `attribute_matchers` or `claims`
- `attribute_matchers` or `claims` with only `iss` and `aud`. The issuer is the
  same for everyone, and GitHub Actions lets any workflow choose its audience.
- A `condition` of `true`

`terraform validate` accepts all of them.

## How to fix

Match something that only your workload has:

```hcl
resource "openai_workspace_workload_identity_federation_rule" "deploy" {
  workspace_id                  = var.workspace_id
  workload_identity_provider_id = openai_workspace_workload_identity_provider.github.id
  principal_id                  = var.principal_id
  audiences                     = ["https://openai.example.com/codex-ci"]
  external_subject              = "repo:example/codex-ci:environment:production"
}
```

For a service account, use `attribute_matchers`:

```hcl
attribute_matchers = {
  sub = "repo:example/api-job:environment:production"
}
```

The rule does not read the identity provider. If its `attribute_conditions`
already allow only your workload, ignore the rule on that resource:

```hcl
# tflint-ignore: openai_federation_rule_missing_condition
resource "openai_tenant_workload_identity_federation_rule" "deploy" {
```

See the [workload identity guide](https://registry.terraform.io/providers/openai/openai/latest/docs/guides/workload-identity).
