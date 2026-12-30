# TFLint Ruleset for OpenAI

[![CI](https://img.shields.io/github/check-runs/SetagGnaw/tflint-ruleset-openai/main?nameFilter=openai-ci%20%28tflint-ruleset-ci-261230%29&label=CI)](https://github.com/SetagGnaw/tflint-ruleset-openai/commits/main)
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

  signing_key = <<-KEY
-----BEGIN PGP PUBLIC KEY BLOCK-----

mQINBGs1j2UBEAC54hy+kN+HhoE90hEXfEXxohBVoFzjvJU33bMLEw3eo5zfInC1
lGCvd1HLpG1X4rDv7CqqqEggBwSE05XYblMgMyV7SLJ+WFbXh393IhjDC3pVnpeS
ivCn3VbU800RLIcNdw9uasuYwLM9N11fq+Egy0oBwFEDyKzflD3HS5bIjKi4PTgl
93UjZxPDT10lAPvGGN78bZ7kTn8xpc1YtQvzfmv4yLI24Jw7NgQkVvLb82WkCF9E
xbu1IMg3DYNRnObcKipgLb+y9GQmIBTD0WqThQ0CyNoTqglf2xE6BNdXNMI/A3a/
gkloVyfF+Ul4NyI4Q7Sdh2eocmja2CxGDGC84J8JdYIRNSgrtw9XewMmrX3DfaMZ
3MIqMkfBwRPg0/MtRwgkxozlP41JlHpS1nAlShqs7R2L8DUAH+/q4U6/zOpjA+Eh
ahvzlP2TxwTWMKZNAlSaWbYolk59h40khDdK3R4+4U3LpYmFm0IW/GHuGcLEwg4R
zTNQ4TdlYeNtgkHfphBvmf5WaictdGeufJpVHG6lgq/yAi3/dOtGfc28P7mWvHpK
0wc3a1llvdQRksSXabkCoEJ7DTY0B4EZZyHIHVM+GQO38+WtuK9AIYDLa4oVwMyV
zDXf+ytZN9bmkgfg+km9vJZx6ktAq8DM8F2rK/B6Oua9L9YvNbk3TIAkwwARAQAB
tB50ZmxpbnQtcnVsZXNldC1vcGVuYWkgcmVsZWFzZXOJAlEEEwEIADsWIQRYmThB
nnogL+WiARaOpSMu/oiRFwUCazWPZQIbAwULCQgHAgIiAgYVCgkICwIEFgIDAQIe
BwIXgAAKCRCOpSMu/oiRF5r/EACBHPQK6NSoWjkNbsLadIcAZhBjIMwH9vyzTjcE
4H40SNhZRM7aJmpXMLULzrOmMCKCsP3qWwDD/TauqhjNQ0+63AUpFUgCRrzg6WoA
FkGukFbvtbnruncS4gzb2d3CvmcaGJpOVDtCeBsdwvseB+xujK/aPbP6IbLB+SZq
n7kabEx0E4R1JiTi5WBQz8ocBykhPZqvBtUg3jhYlyjrOdPdLyvYoo5KNPXXWSVU
oaYoTl900JsdkyyGS4oeb5AsTDDex8g6Ua5K1SrumvJVJYe7UxstjX7jqU0oKI6j
Tp3bRJMMNsXC0h/Mgz7Pxjuk9/6SzDnQhPxBxuVp+d4/GrxjNgWA5crLJXjsoqfo
BB0vT9bQOLBfcrWRLf9I1S9WQjfZfbHJtvWE/zuTxNKx6psceqvLuPzqEG6cRmvC
piYsTu0f7VtcC+8a05MaosS3A2qlXflwbiiJjYQAOX/Wfk7txzagCVbrPs32tO7S
6enfT3VnFuolUEmrefynMQJfD7xVsZP0aWpwSGi0MZ7Zmm0LJOoWMLOOHaDqYCHl
tfwObLm7zEJESiXwZGW+Ok7BGQtTcPL3HQcwfLq5YHAhlMG0B8HrKCqYiz/zOOsJ
6JskioQ0HOu1EsHSQsrNVWxRl2gP5RwTsVEfBd84UjxOx1gnzX5x6rU0Nxbys2dA
v4VopA==
=MmNm
-----END PGP PUBLIC KEY BLOCK-----
  KEY
}
```

Use the latest version from the
[releases page](https://github.com/SetagGnaw/tflint-ruleset-openai/releases).
If there is no release yet, [build from source](#building-from-source).

With `signing_key`, TFLint checks that the release was signed with
[this project's key](docs/signing-key.asc).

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
