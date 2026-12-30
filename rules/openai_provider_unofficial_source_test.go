package rules

import "testing"

func TestOpenAIProviderUnofficialSource(t *testing.T) {
	runCases(t, NewOpenAIProviderUnofficialSourceRule(), []ruleCase{
		{
			name: "another namespace",
			content: `
terraform {
  required_providers {
    openai = {
      source = "example/openai"
    }
  }
}`,
			want: []string{"4: `example/openai` is not the official OpenAI provider"},
		},
		{
			name: "another namespace under another local name",
			content: `
terraform {
  required_providers {
    gpt = {
      source = "registry.terraform.io/example/openai"
    }
  }
}`,
			want: []string{"4: `registry.terraform.io/example/openai` is not the official"},
		},
		{
			name: "official namespace on another registry",
			content: `
terraform {
  required_providers {
    openai = {
      source = "registry.example.com/openai/openai"
    }
  }
}`,
			want: []string{"4: `registry.example.com/openai/openai` is not the official"},
		},
		{
			name: "no source",
			content: `
terraform {
  required_providers {
    openai = {
      version = "~> 2.5"
    }
  }
}`,
			want: []string{"3: `openai` has no `source`"},
		},
		{
			name: "official source and other providers",
			content: `
terraform {
  required_providers {
    openai = {
      source  = "openai/openai"
      version = "~> 2.5"
    }
    terraform = {
      source = "registry.terraform.io/openai/openai"
    }
    opentofu = {
      source = "registry.opentofu.org/openai/openai"
    }
    uppercase = {
      source = "Registry.Terraform.io/OpenAI/OpenAI"
    }
    aws = {
      source = "hashicorp/aws"
    }
    random = {
      version = "~> 3.0"
    }
  }
}`,
		},
	})
}
