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

`checksums.txt` in each release is signed with
[this project's key](docs/signing-key.asc). TFLint checks the signature when you
set `signing_key`, as the [README](README.md#installation) shows.

To check it yourself, download `checksums.txt` and `checksums.txt.sig`, then run:

```sh
gpg --import docs/signing-key.asc
gpg --verify checksums.txt.sig checksums.txt
```

The key's fingerprint is `589938419E7A202FE5A201168EA5232EFE889117`.
