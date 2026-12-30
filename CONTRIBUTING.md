# Contributing

Thank you for helping. You can report a bug, suggest a rule, improve the docs,
or send code. Everyone taking part follows the
[Code of Conduct](CODE_OF_CONDUCT.md).

Report security problems privately, as [SECURITY.md](SECURITY.md) describes.

## Before you start

- For a small fix, open a pull request directly.
- For a new rule or a change in behavior, open an issue first. That way we can
  agree on the rule before you write it.

## Set up

You need [Go](https://go.dev/dl/) 1.26 or later. The integration tests also need
[TFLint](https://github.com/terraform-linters/tflint#installation), and
`make lint` needs
[golangci-lint](https://golangci-lint.run/docs/welcome/install/) v2.

Fork and clone the repository, then run `make test`.

| Command | What it does |
| --- | --- |
| `make build` | Builds the plugin |
| `make test` | Runs the unit tests |
| `make e2e` | Runs the built plugin inside TFLint |
| `make lint` | Runs golangci-lint |
| `make install` | Installs the plugin to `~/.tflint.d/plugins` |

## What makes a good rule

- **It finds something new.** `terraform validate` already checks types,
  required arguments, and allowed values. A rule should catch what it misses.
- **It has a source.** Link the provider or API documentation that shows why the
  configuration is wrong.
- **It avoids false positives.** If a value is not known, report nothing.
- **It is off by default if it is a matter of taste.** Return `false` from
  `Enabled` when a valid configuration can break the rule on purpose.

Severities follow this scale:

| Severity | Use it for |
| --- | --- |
| `ERROR` | A configuration that fails or exposes a secret |
| `WARNING` | A configuration that works but is likely a mistake |
| `NOTICE` | A suggestion, such as a newer resource type |

## Add a rule

1. Create `rules/<rule_name>.go`. The name starts with `openai_`. Copy an
   existing rule, such as
   [openai_project_role_name_as_id.go](rules/openai_project_role_name_as_id.go).
2. Create `rules/<rule_name>_test.go`. Cover a bad configuration, a good one,
   and one with unknown values.
3. Register the rule in [rules.go](rules/rules.go).
4. Document it in `docs/rules/<rule_name>.md`, and add a row to the table in the
   [README](README.md#rules). A test fails if either is missing.
5. Add an example to [integration/testdata](integration/testdata/) and the
   expected issue to
   [integration_test.go](integration/integration_test.go).

The provider uses nested attributes (`workspace_target = {}`), not nested blocks.
TFLint's schema cannot reach inside them. Use `attribute` from
[rules-helper.go](rules/rules-helper.go) instead.

The unit test runner cannot evaluate a reference to a resource, such as
`openai_project.example.id`. Test those in
[integration/testdata/good](integration/testdata/good/main.tf).

## Open a pull request

- Keep each pull request to one change, and add tests for it.
- Run `make test`, `make e2e`, and `make lint` first. Google Cloud Build runs them
  too, on Linux. If you are not a maintainer, one must first comment `/gcbrun` on
  your pull request to start the checks.
- Use fake values in examples and tests. Never commit a real credential.

By contributing, you agree to license your work under the
[Mozilla Public License 2.0](LICENSE).

## Release (maintainers)

Push a version tag from `main`. Google Cloud Build builds the binaries, signs the
checksums, and publishes them with generated notes:

```sh
git tag v0.1.0
git push origin v0.1.0
```

Then update the version in the README's installation example.

If GitHub does not start the build, start it by hand:

```sh
gcloud builds triggers run openai-release \
  --project=tflint-ruleset-ci-261230 \
  --region=us-central1 --tag=v0.1.0
```

The builds are in [.cloudbuild](.cloudbuild/), and
[terraform/cloud-build](terraform/cloud-build/main.tf) sets them up in a Google
Cloud project shared with
[tflint-ruleset-anthropic](https://github.com/SetagGnaw/tflint-ruleset-anthropic).

### Replace the GitHub token

The release build uses a fine-grained GitHub token for this repository, with read
and write access to contents. When it expires, create a new one and run this.
Paste the token at the prompt, then press Enter. The token is not shown:

```sh
printf 'Token: ' && read -rs TOKEN && printf %s "$TOKEN" |
  gcloud secrets versions add openai-github-release-token \
    --project=tflint-ruleset-ci-261230 --data-file=-
unset TOKEN
```
