# openai_credential_in_plan

Reports provider credentials that come from a variable without
`ephemeral = true`.

This rule is enabled by default, with severity `WARNING`.

## Example

```hcl
variable "admin_key" {
  type      = string
  sensitive = true
}

provider "openai" {
  admin_api_key = var.admin_key
}
```

```text
Warning: `admin_api_key` uses `var.admin_key`, which Terraform saves in plan files. Set the `OPENAI_ADMIN_KEY` environment variable instead, or declare the variable with `ephemeral = true`. (openai_credential_in_plan)
```

The rule checks `admin_api_key`, `api_key`, `tenant_admin_api_key`, and
`workspace_admin_api_key`. It does not follow local values.

## Why

A saved plan contains the values of ordinary variables. `sensitive = true` only
hides a value in the output. Anyone who can read the plan file, such as a CI
artifact, can read the key.

The provider documentation says to keep admin keys out of variables, and marks
`admin_api_key` as deprecated for this reason. `terraform validate` does not
warn about it.

## How to fix

Remove the argument, and set the environment variable for both `terraform plan`
and `terraform apply`. The [hardcoded secret rule](openai_hardcoded_secret.md#how-to-fix)
lists the variable for each argument.

If you need the argument, for example with a custom endpoint, use an ephemeral
variable (Terraform 1.10 or later):

```hcl
variable "project_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

provider "openai" {
  api_key  = var.project_key
  base_url = "https://gateway.example.com/v1"
}
```

See [Authentication](https://registry.terraform.io/providers/openai/openai/latest/docs#authentication) in the provider documentation.
