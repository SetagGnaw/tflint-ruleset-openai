package rules

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/helper"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// ruleCase is a configuration and the issues that a rule must report for it.
type ruleCase struct {
	name string
	// filename defaults to main.tf. Use main.tf.json to test JSON syntax.
	filename string
	content  string
	// want has one `<line>: <start of the message>` entry for each issue,
	// ordered by line. Leave it empty if the rule must report nothing.
	want []string
}

// runCases checks a rule against each case.
func runCases(t *testing.T, rule tflint.Rule, cases []ruleCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filename := tc.filename
			if filename == "" {
				filename = "main.tf"
			}
			runner := helper.TestRunner(t, map[string]string{filename: strings.TrimPrefix(tc.content, "\n")})
			if err := rule.Check(runner); err != nil {
				t.Fatalf("Check returned an error: %s", err)
			}

			issues := runner.Issues
			sort.SliceStable(issues, func(i, j int) bool {
				return issues[i].Range.Start.Line < issues[j].Range.Start.Line
			})
			var got []string
			for _, issue := range issues {
				got = append(got, fmt.Sprintf("%d: %s", issue.Range.Start.Line, issue.Message))
			}

			if len(got) != len(tc.want) {
				t.Fatalf("got %d issues, want %d\ngot:  %q\nwant: %q", len(got), len(tc.want), got, tc.want)
			}
			for i := range got {
				if !strings.HasPrefix(got[i], tc.want[i]) {
					t.Errorf("issue %d\ngot:  %s\nwant: %s", i, got[i], tc.want[i])
				}
			}
		})
	}
}
