package rules

import (
	"slices"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

const docsURL = "https://github.com/SetagGnaw/tflint-ruleset-openai/blob/main/docs/rules/"

// docsLink returns the documentation URL of a rule.
func docsLink(ruleName string) string {
	return docsURL + ruleName + ".md"
}

// attributeSchema returns a schema that reads the named top-level attributes.
func attributeSchema(names ...string) *hclext.BodySchema {
	schema := &hclext.BodySchema{}
	for _, name := range names {
		schema.Attributes = append(schema.Attributes, hclext.AttributeSchema{Name: name})
	}
	return schema
}

// resources returns all resources of a type, with the named top-level attributes.
func resources(runner tflint.Runner, resourceType string, names ...string) ([]*hclext.Block, error) {
	content, err := runner.GetResourceContent(resourceType, attributeSchema(names...), nil)
	if err != nil {
		return nil, err
	}
	return content.Blocks, nil
}

// providerAttributes returns the named arguments that the OpenAI provider
// blocks set, in the order of names for each block.
func providerAttributes(runner tflint.Runner, names ...string) ([]*hclext.Attribute, error) {
	content, err := runner.GetProviderContent("openai", attributeSchema(names...), nil)
	if err != nil {
		return nil, err
	}

	var attributes []*hclext.Attribute
	for _, block := range content.Blocks {
		for _, name := range names {
			if attr, ok := block.Body.Attributes[name]; ok {
				attributes = append(attributes, attr)
			}
		}
	}
	return attributes, nil
}

// variable is the part of a `variable` block that the rules use.
type variable struct {
	ephemeral bool
	validated bool
}

// variables returns the variables that the module declares, by name.
func variables(runner tflint.Runner) (map[string]variable, error) {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{{
			Type:       "variable",
			LabelNames: []string{"name"},
			Body: &hclext.BodySchema{
				Attributes: []hclext.AttributeSchema{{Name: "ephemeral"}},
				Blocks:     []hclext.BlockSchema{{Type: "validation", Body: &hclext.BodySchema{}}},
			},
		}},
	}, nil)
	if err != nil {
		return nil, err
	}

	declared := map[string]variable{}
	for _, block := range content.Blocks {
		ephemeral, ok := block.Body.Attributes["ephemeral"]
		declared[block.Labels[0]] = variable{
			ephemeral: ok && isTrue(ephemeral.Expr),
			validated: len(block.Body.Blocks) > 0,
		}
	}
	return declared, nil
}

// variableReferences returns the names of the variables that an expression
// uses directly. It does not follow local values.
func variableReferences(expr hcl.Expression) []string {
	var names []string
	for _, traversal := range expr.Variables() {
		if traversal.RootName() != "var" || len(traversal) < 2 {
			continue
		}
		if attr, ok := traversal[1].(hcl.TraverseAttr); ok && !slices.Contains(names, attr.Name) {
			names = append(names, attr.Name)
		}
	}
	return names
}

// blockAttribute returns the value of a top-level attribute. It reports false
// if the attribute is absent or null.
func blockAttribute(block *hclext.Block, name string) (hcl.Expression, bool) {
	attr, ok := block.Body.Attributes[name]
	if !ok || isNull(attr.Expr) {
		return nil, false
	}
	return attr.Expr, true
}

// attribute returns the value of a key in an object expression. The provider
// uses nested attributes (`workspace_target = {}`) rather than blocks, so
// TFLint's schema cannot reach them. It reports false if the key is absent or
// null, or if the expression is not written as an object, such as `var.target`.
func attribute(expr hcl.Expression, name string) (hcl.Expression, bool) {
	pairs, diags := hcl.ExprMap(expr)
	if diags.HasErrors() {
		return nil, false
	}
	for _, pair := range pairs {
		if key, ok := staticString(pair.Key); ok && key == name {
			return pair.Value, !isNull(pair.Value)
		}
	}
	return nil, false
}

// staticValue returns the value of an expression that has no references and no
// function calls.
func staticValue(expr hcl.Expression) (cty.Value, bool) {
	value, diags := expr.Value(&hcl.EvalContext{})
	if diags.HasErrors() || !value.IsWhollyKnown() {
		return cty.NilVal, false
	}
	return value, true
}

// staticString is staticValue for strings.
func staticString(expr hcl.Expression) (string, bool) {
	value, ok := staticValue(expr)
	if !ok || value.IsNull() || value.Type() != cty.String {
		return "", false
	}
	return value.AsString(), true
}

// isNull reports whether an expression is a literal null, which Terraform
// treats as an attribute that is not set.
func isNull(expr hcl.Expression) bool {
	value, ok := staticValue(expr)
	return ok && value.IsNull()
}

// isTrue reports whether an expression is a literal true. Terraform also
// accepts the string "true".
func isTrue(expr hcl.Expression) bool {
	value, ok := staticValue(expr)
	if !ok {
		return false
	}
	value, err := convert.Convert(value, cty.Bool)
	return err == nil && !value.IsNull() && value.True()
}

// knownValue evaluates an expression, including its variables, as the given
// type. It reports false if the value is null, not known until apply, or of
// another type.
func knownValue(runner tflint.Runner, expr hcl.Expression, wantType cty.Type) (cty.Value, bool, error) {
	var value cty.Value
	if err := runner.EvaluateExpr(expr, &value, nil); err != nil {
		return cty.NilVal, false, err
	}
	value, _ = value.Unmark()
	value, err := convert.Convert(value, wantType)
	if err != nil || !value.IsKnown() || value.IsNull() {
		return cty.NilVal, false, nil
	}
	return value, true, nil
}
