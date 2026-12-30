# openai_provider_unofficial_source

Reports an OpenAI provider whose source address is not the official
`openai/openai`.

This rule is enabled by default, with severity `WARNING`.

## Example

```hcl
terraform {
  required_providers {
    openai = {
      source = "example/openai"
    }
  }
}
```

```text
Warning: `example/openai` is not the official OpenAI provider, and could read your OpenAI credentials. The official source is `openai/openai`. (openai_provider_unofficial_source)
```

The rule also reports an `openai` entry without a `source`. Terraform then
looks for `hashicorp/openai`.

## Why

A provider runs with access to your OpenAI credentials.
`openai/openai` is the only official address.

The rule accepts these sources:

- `openai/openai`
- `registry.terraform.io/openai/openai`
- `registry.opentofu.org/openai/openai`

Any other hostname is reported, such as
`registry.example.com/openai/openai`. That address points to a different
registry, which could serve a different provider under the same name.

A [provider mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#provider-installation)
does not need another source. You set it in the Terraform CLI configuration, and
`source` stays `openai/openai`.

## How to fix

```hcl
terraform {
  required_providers {
    openai = {
      source  = "openai/openai"
      version = "~> 2.5"
    }
  }
}
```

If you use a community provider on purpose, turn this rule off.

If you trust a private registry that hosts the official provider, ignore the
rule on that line:

```hcl
terraform {
  required_providers {
    openai = {
      # tflint-ignore: openai_provider_unofficial_source
      source  = "registry.example.com/openai/openai"
      version = "~> 2.5"
    }
  }
}
```

See [Example Usage](https://registry.terraform.io/providers/openai/openai/latest/docs#example-usage) in the provider documentation.
