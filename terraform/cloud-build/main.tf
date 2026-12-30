# Builds this repository with Google Cloud Build. Pull requests and pushes to
# `main` run the checks, and a version tag publishes a signed release. Machines
# run only while a build runs.
#
# The Google Cloud project is shared with tflint-ruleset-anthropic, whose
# Terraform sets up the budget alert. Names here start with `openai-`, so that
# the two do not clash. The project already has a GitHub connection. To use
# another project, first enable its APIs and create the connection. The command
# prints a link that you open to approve the Cloud Build GitHub App:
#
#   gcloud builds connections create github github --region=us-central1
#
# Terraform creates the secrets without values. CONTRIBUTING.md shows how to add
# the GitHub token.

terraform {
  required_version = ">= 1.5"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"
    }
  }
}

variable "project_id" {
  description = "The Google Cloud project that runs the builds."
  type        = string
}

variable "region" {
  description = "The region of the GitHub connection and the builds."
  type        = string
  default     = "us-central1"
}

provider "google" {
  project = var.project_id
  region  = var.region
}

resource "google_cloudbuildv2_repository" "ruleset" {
  name              = "tflint-ruleset-openai"
  location          = var.region
  parent_connection = "github"
  remote_uri        = "https://github.com/SetagGnaw/tflint-ruleset-openai.git"
}

# Only the release build can read the secrets, so each build has its own account.
resource "google_service_account" "build" {
  for_each = {
    ci      = "Runs the OpenAI ruleset's checks"
    release = "Publishes the OpenAI ruleset's releases"
  }

  account_id   = "openai-build-${each.key}"
  display_name = each.value
}

resource "google_project_iam_member" "logs" {
  for_each = google_service_account.build

  project = var.project_id
  role    = "roles/logging.logWriter"
  member  = each.value.member
}

resource "google_secret_manager_secret" "release" {
  for_each = toset(["openai-github-release-token", "openai-release-signing-key"])

  secret_id = each.key

  replication {
    auto {}
  }

  # Users pin the public half of the signing key, so do not lose this one.
  lifecycle {
    prevent_destroy = true
  }
}

resource "google_secret_manager_secret_iam_member" "release" {
  for_each = google_secret_manager_secret.release

  secret_id = each.value.id
  role      = "roles/secretmanager.secretAccessor"
  member    = google_service_account.build["release"].member
}

resource "google_cloudbuild_trigger" "ci" {
  name               = "openai-ci"
  description        = "Checks each push to main"
  location           = var.region
  service_account    = google_service_account.build["ci"].id
  filename           = ".cloudbuild/ci.yaml"
  include_build_logs = "INCLUDE_BUILD_LOGS_WITH_STATUS"

  repository_event_config {
    repository = google_cloudbuildv2_repository.ruleset.id
    push {
      branch = "^main$"
    }
  }

  depends_on = [google_project_iam_member.logs]
}

# A pull request can change the build steps, so a maintainer must comment
# `/gcbrun` to check one from someone else. The build's account cannot read the
# secrets.
resource "google_cloudbuild_trigger" "pull_request" {
  name               = "openai-pull-request"
  description        = "Checks each pull request"
  location           = var.region
  service_account    = google_service_account.build["ci"].id
  filename           = ".cloudbuild/ci.yaml"
  include_build_logs = "INCLUDE_BUILD_LOGS_WITH_STATUS"

  repository_event_config {
    repository = google_cloudbuildv2_repository.ruleset.id
    pull_request {
      branch          = "^main$"
      comment_control = "COMMENTS_ENABLED_FOR_EXTERNAL_CONTRIBUTORS_ONLY"
    }
  }

  depends_on = [google_project_iam_member.logs]
}

resource "google_cloudbuild_trigger" "release" {
  name            = "openai-release"
  description     = "Publishes a release for each version tag"
  location        = var.region
  service_account = google_service_account.build["release"].id
  filename        = ".cloudbuild/release.yaml"

  repository_event_config {
    repository = google_cloudbuildv2_repository.ruleset.id
    push {
      tag = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"
    }
  }

  depends_on = [
    google_project_iam_member.logs,
    google_secret_manager_secret_iam_member.release,
  ]
}
