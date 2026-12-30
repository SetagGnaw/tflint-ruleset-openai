# TFLint Ruleset for OpenAI

[![CI](https://github.com/SetagGnaw/tflint-ruleset-openai/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/SetagGnaw/tflint-ruleset-openai/actions/workflows/ci.yml)
[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-blue.svg)](LICENSE)

A [TFLint](https://github.com/terraform-linters/tflint) plugin for the
[OpenAI Terraform provider](https://github.com/openai/terraform-provider-openai).
It finds mistakes that `terraform validate` accepts, such as hardcoded secrets
and federation rules that match any identity. It needs no OpenAI credentials.

> [!NOTE]
> This is a community project. It is not made, endorsed, or supported by
> OpenAI.

## Requirements

- TFLint v0.46 or later
- Go 1.26 or later, only to build from source

## Installation

Add the plugin to `.tflint.hcl`, then run `tflint --init`:

```hcl
plugin "openai" {
  enabled = true
  version = "0.1.0"
  source  = "github.com/SetagGnaw/tflint-ruleset-openai"
}
```

Use the latest version from the
[releases page](https://github.com/SetagGnaw/tflint-ruleset-openai/releases).
If there is no release yet, [build from source](#building-from-source).

## Rules

| Name | Description | Severity | Enabled |
| --- | --- | --- | --- |
| [openai_credential_in_plan](docs/rules/openai_credential_in_plan.md) | Credentials from variables that Terraform saves in plan files | WARNING | ✔ |
| [openai_external_key_missing_create_before_destroy](docs/rules/openai_external_key_missing_create_before_destroy.md) | External keys that are deleted before their replacement exists | WARNING | ✔ |
| [openai_federation_rule_missing_condition](docs/rules/openai_federation_rule_missing_condition.md) | Federation rules that do not restrict the external identity | ERROR | ✔ |
| [openai_hardcoded_secret](docs/rules/openai_hardcoded_secret.md) | Credentials written as plain text | ERROR | ✔ |
| [openai_health_alert_rule_invalid_argument](docs/rules/openai_health_alert_rule_invalid_argument.md) | Health alert rules with missing or out-of-range arguments | ERROR | ✔ |
| [openai_project_role_name_as_id](docs/rules/openai_project_role_name_as_id.md) | Project role names where the API needs a role ID | ERROR | ✔ |
| [openai_provider_unofficial_source](docs/rules/openai_provider_unofficial_source.md) | OpenAI providers from an unofficial source address | WARNING | ✔ |
| [openai_unrestricted_base_url](docs/rules/openai_unrestricted_base_url.md) | API endpoints from variables without validation | WARNING | |

To turn a rule on or off, add a `rule` block to `.tflint.hcl`:

```hcl
rule "openai_unrestricted_base_url" {
  enabled = true
}
```

## Building from source

`make install` builds the plugin and copies it to `~/.tflint.d/plugins`:

```sh
git clone \
  https://github.com/SetagGnaw/tflint-ruleset-openai.git
cd tflint-ruleset-openai
make install
```

Then enable it in `.tflint.hcl`, without `version` or `source`:

```hcl
plugin "openai" {
  enabled = true
}
```

## Contributing

Contributions are welcome, from typo fixes to new rules. Start with
[CONTRIBUTING.md](CONTRIBUTING.md), or
[suggest a rule](https://github.com/SetagGnaw/tflint-ruleset-openai/issues/new?template=rule_request.yml).

## License

[Mozilla Public License 2.0](LICENSE)
