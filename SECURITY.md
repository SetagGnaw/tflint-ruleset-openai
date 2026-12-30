# Security policy

## Report a vulnerability

Please do not open a public issue. Use
[GitHub's private reporting form](https://github.com/SetagGnaw/tflint-ruleset-openai/security/advisories/new)
and include:

- The version of the plugin and of TFLint
- The steps or configuration that show the problem
- What an attacker could do with it

Remove any real credentials from the report.

This is a volunteer project, so replies can take a few days. Fixes go into a new
release of the latest version. Older versions do not get fixes.

## Other problems

- A rule that misses a problem or reports a false one is a
  [normal bug](https://github.com/SetagGnaw/tflint-ruleset-openai/issues/new?template=bug_report.yml).
- For the provider itself, see
  [its security policy](https://github.com/openai/terraform-provider-openai/security/policy).

## Verify a release

Each release has a GitHub attestation for `checksums.txt`. To check it, download
the file and run:

```sh
gh attestation verify checksums.txt \
  --repo SetagGnaw/tflint-ruleset-openai
```
