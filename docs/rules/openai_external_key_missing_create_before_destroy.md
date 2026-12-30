# openai_external_key_missing_create_before_destroy

Reports `openai_external_key` resources without `create_before_destroy = true`.

This rule is enabled by default, with severity `WARNING`.

## Example

```hcl
resource "openai_external_key" "production" {
  name        = "production"
  kms_arn     = aws_kms_key.openai.arn
  role_arn    = aws_iam_role.openai.arn
  external_id = var.openai_organization_id
}
```

```text
Warning: Every change replaces this key, and Terraform deletes the old one first. That fails while a project uses it. Set `create_before_destroy = true` in a `lifecycle` block. (openai_external_key_missing_create_before_destroy)
```

## Why

The API cannot update a key registration, so a change to any argument replaces
it. By default, Terraform deletes the old registration before it creates the new
one. Projects must move off a registration before it can be deleted.

## How to fix

```hcl
resource "openai_external_key" "production" {
  name        = "production"
  kms_arn     = aws_kms_key.openai.arn
  role_arn    = aws_iam_role.openai.arn
  external_id = var.openai_organization_id

  lifecycle {
    create_before_destroy = true
  }
}
```

Terraform then creates the new registration, moves the projects in this
configuration to it, and deletes the old one. Move any other projects yourself.

See [`openai_external_key`](https://registry.terraform.io/providers/openai/openai/latest/docs/resources/external_key).
