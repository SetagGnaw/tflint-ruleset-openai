# openai_unrestricted_base_url

Reports API endpoints that come from a variable without a `validation` block.

This rule is **disabled by default**, with severity `WARNING`. It matters most
where other people can set variables, such as in a shared pipeline. To enable
it:

```hcl
rule "openai_unrestricted_base_url" {
  enabled = true
}
```

## Example

```hcl
variable "base_url" {
  type = string
}

provider "openai" {
  base_url = var.base_url
}
```

```text
Warning: `base_url` uses `var.base_url`, which has no `validation` block. Whoever sets it chooses where the provider sends your OpenAI credentials. (openai_unrestricted_base_url)
```

The rule checks `base_url`, `tenant_base_url`, and `workspace_base_url`. It does
not follow local values, or check what the `validation` block allows.

## Why

`terraform plan` can already send credentials to the endpoint, before anyone
approves the apply. Someone who can set the variable could receive them.

`OPENAI_ADMIN_KEY` goes to a custom `base_url` even if you do not set
`admin_api_key`.

## How to fix

Write the URL in the configuration. If it must vary, allow only the endpoints
that you trust:

```hcl
variable "base_url" {
  type = string

  validation {
    condition = contains([
      "https://api.openai.com/v1",
      "https://gateway.example.com/v1",
    ], var.base_url)
    error_message = "Use an approved endpoint."
  }
}
```

See [Custom API origins](https://registry.terraform.io/providers/openai/openai/latest/docs#custom-api-origins) in the provider documentation.
