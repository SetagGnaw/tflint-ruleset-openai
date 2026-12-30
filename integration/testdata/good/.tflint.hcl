plugin "terraform" {
  enabled = false
}

plugin "openai" {
  enabled = true
}

rule "openai_unrestricted_base_url" {
  enabled = true
}
