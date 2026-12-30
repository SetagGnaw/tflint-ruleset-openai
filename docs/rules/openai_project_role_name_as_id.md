# openai_project_role_name_as_id

Reports the name of a built-in project role where the API needs the role's ID.

This rule is enabled by default, with severity `ERROR`.

## Example

```hcl
resource "openai_project_user_role" "member" {
  project_id = openai_project.example.project_id
  user_id    = var.user_id
  role_id    = "member"
}
```

```text
Error: `role_id` takes a role ID, but `member` is a role name. Use `role-api-project-member`. (openai_project_role_name_as_id)
```

The rule checks:

- `role` of `openai_project_group`
- `role_id` of `openai_project_group_role` and `openai_project_user_role`

## Why

These arguments take a role ID, but `terraform validate` accepts any string. The
name is an easy mistake, because `role` of `openai_project_user` and
`openai_invite` does take a name.

## How to fix

Use the ID of the built-in role:

| Role | ID |
| --- | --- |
| Member | `role-api-project-member` |
| Owner | `role-api-project-owner` |
| Viewer | `role-api-project-viewer` |

```hcl
resource "openai_project_user_role" "member" {
  project_id = openai_project.example.project_id
  user_id    = var.user_id
  role_id    = "role-api-project-member"
}
```

For a custom role, use `openai_project_role.example.role_id` or the
`openai_project_roles` data source.

See [Project roles](https://registry.terraform.io/providers/openai/openai/latest/docs#project-roles) in the provider documentation.
