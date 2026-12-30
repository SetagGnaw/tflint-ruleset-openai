// Command tflint-ruleset-openai is a TFLint plugin for the OpenAI Terraform
// provider.
package main

import (
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"

	"github.com/SetagGnaw/tflint-ruleset-openai/rules"
)

// version is set from the Git tag at release time. See .goreleaser.yml.
var version = "0.0.0-dev"

func main() {
	plugin.Serve(&plugin.ServeOpts{
		RuleSet: &tflint.BuiltinRuleSet{
			Name:    "openai",
			Version: version,
			Rules:   rules.All(),
		},
	})
}
