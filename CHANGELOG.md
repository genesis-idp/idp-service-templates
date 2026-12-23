# Changelog

Release notes for the golden-path reusable workflow. Versions follow
[Semantic Versioning](https://semver.org/). Services pin the major tag (`@v1`),
which moves to each new minor and patch release. release-please writes this
file from Conventional Commits.

## [1.5.0](https://github.com/genesis-idp/idp-service-templates/compare/v1.4.0...v1.5.0) (2026-12-23)


### Features

* seed idp-service-templates from idp-reference-architecture 36b4a84 ([d996ffe](https://github.com/genesis-idp/idp-service-templates/commit/d996ffe5d5fc26454715f2790c778cf166412eb9))

## 1.5.0 (2026-12-05)

### Features

- Add the `pr-risk` job: score each pull request's blast radius, label it,
  request the teams it touches, and optionally post an AI pre-review. Callers
  grant `pull-requests: write`.
- `pr-risk` estimates the monthly cost of each `platform.yaml` change, comments
  it on the pull request, and routes increases over 250 USD a month to FinOps.

## 1.4.0 (2026-12-04)

### Features

- Read the blueprint from `spec.blueprint` in `platform.yaml`;
  `deployment-target` becomes an optional override.
- Add `pre-build-hook` and `post-deploy-hook` inputs for team-specific steps.
- Read Azure connection settings from GitHub environment variables and use
  per-service remote state.

## 1.3.0

### Features

- Port to Azure: OIDC sign-in, Azure Container Registry, Terraform with the
  `azurerm` backend.

## 1.0.0

- First release: validate, build, scan, sign, apply, and update GitOps.
