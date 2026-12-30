package rules

import (
	"maps"
	"slices"
)

// credentialVariables maps each provider argument that holds a credential to
// the environment variable that can replace it.
var credentialVariables = map[string]string{
	"admin_api_key":           "OPENAI_ADMIN_KEY",
	"api_key":                 "OPENAI_API_KEY",
	"tenant_admin_api_key":    "OPENAI_TENANT_ADMIN_KEY",
	"workspace_admin_api_key": "OPENAI_WORKSPACE_ADMIN_KEY",
}

// credentialNames lists the provider arguments in credentialVariables.
var credentialNames = slices.Sorted(maps.Keys(credentialVariables))
