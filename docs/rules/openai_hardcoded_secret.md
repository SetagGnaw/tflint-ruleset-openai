# openai_hardcoded_secret

Reports provider credentials that are written as plain text.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
provider "openai" {
  admin_api_key = "example-key"
}
```

```text
Error: `admin_api_key` is hardcoded. Set the `OPENAI_ADMIN_KEY` environment variable instead. (openai_hardcoded_secret)
```

The rule does not check the default values of variables.

## Why

Anyone who can read the repository can read the key, including in its Git
history. An admin key can manage the whole organization.

## How to fix

Replace the key at its source first, because the old one is exposed. Then remove
it from the configuration and set the environment variable for both
`terraform plan` and `terraform apply`:

| Argument | Environment variable |
| --- | --- |
| `admin_api_key` | `OPENAI_ADMIN_KEY` |
| `api_key` | `OPENAI_API_KEY` |
| `tenant_admin_api_key` | `OPENAI_TENANT_ADMIN_KEY` |
| `workspace_admin_api_key` | `OPENAI_WORKSPACE_ADMIN_KEY` |

With a custom endpoint, such as `base_url`, the provider ignores the matching
variable, unless it is `OPENAI_ADMIN_KEY`. Use an
[ephemeral variable](openai_credential_in_plan.md#how-to-fix) there.

See [Authentication](https://registry.terraform.io/providers/openai/openai/latest/docs#authentication) in the provider documentation.
