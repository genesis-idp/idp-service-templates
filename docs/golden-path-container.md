# Reusable workflows

This directory represents the platform's shared CI/CD repository. It contains:

- `golden-path-container.yml`, a reusable GitHub Actions workflow that every
  service calls instead of maintaining its own pipeline.
- `service-smoke.yml`, a reusable workflow that tests a Node.js or Go
  service, builds its image, checks that it runs as non-root, probes its health
  endpoint, and checks that it stops cleanly on `SIGTERM`. It needs no
  secrets and no other repository, so a clean checkout of a service can prove
  it builds and starts.
- Release automation that publishes semantic version tags.
- `rulesets/`, the organization rulesets that make the workflow's checks
  required.

## Jobs

The workflow runs five jobs in order. Each job starts only if the previous job
succeeds, so infrastructure always exists before the application that needs it.
On pull requests, a sixth job, `pr-risk`, runs beside the first one.

| Job | What it does | Runs on |
|---|---|---|
| `validate-contract-and-dockerfile` | Validates `platform.yaml` against the JSON Schema, runs the FinOps, data-protection, blueprint, and Chainguard policies with Conftest, resolves the blueprint from the catalog, and runs the service's pre-build hook. | Every push and pull request |
| `pr-risk` | Scores the pull request's blast radius with the `platform.pr_risk` policy, labels it `risk/low`, `risk/medium`, or `risk/high`, requests the teams that the changed files and contract fields name, and writes the reasons to the job summary. If `platform.yaml` changes the estimated monthly cost (`platform.cost`), it keeps one comment on the pull request up to date with the cost by environment, and an increase of more than 250 USD a month requests a FinOps review. If the caller provides `ANTHROPIC_API_KEY`, it also posts an advisory AI pre-review comment. It doesn't fail the build: rulesets and CODEOWNERS still decide who must approve. | Pull requests |
| `build-scan-and-sign` | Builds the image, scans it with Trivy, pushes it to Azure Container Registry with an SBOM, signs it with Cosign keyless signing, and attests SLSA build provenance. | Every push and pull request. Pull requests build and scan, but don't push or sign. |
| `infra-apply` | Applies the Terraform blueprint that `spec.blueprint` selects. For `hybrid-k8s`, the apply finishes only after the database, queue, and Key Vault secret exist. For `serverless`, it also deploys the signed image to Azure Container Apps. | Pushes to `main` |
| `update-gitops` | Sets the image tag and digest in the `dev` overlay, syncs `tier` and `migrations` from `platform.yaml`, and opens a promotion pull request for `staging` and `prod`. | Pushes to `main`, AKS blueprints only |
| `post-deploy-hook` | Runs the service's post-deploy hook, for example a smoke test, with read-only permissions and no cloud credentials. | After a deployment, if the hook exists |

## Call the workflow

A service calls the workflow from its own repository:

```yaml
permissions:
  contents: read
  id-token: write
  attestations: write
  pull-requests: write
jobs:
  golden-path:
    uses: genesis-idp/idp-service-templates/.github/workflows/golden-path-container.yml@v1
    secrets: inherit
```

For the complete caller, see `1-app-order-processor/.github/workflows/ci.yml`.

## Inputs and secrets

| Name | Type | Default | Description |
|---|---|---|---|
| `contract-path` | Input | `platform.yaml` | Path to the service contract. |
| `dockerfile` | Input | `Dockerfile` | Path to the Dockerfile. |
| `deployment-target` | Input | `""` | Optional override for `spec.blueprint`, for example to test a migration. Leave it empty in normal use. |
| `pre-build-hook` | Input | `.platform/hooks/pre-build.sh` | Script that runs in the validate job, if it exists. Read-only, no cloud credentials. |
| `post-deploy-hook` | Input | `.platform/hooks/post-deploy.sh` | Script that runs after deployment, if it exists. Receives `SERVICE`, `BLUEPRINT`, and `IMAGE_DIGEST`. |
| `platform-contracts-repo` | Input | `genesis-idp/idp-reference-architecture` | Repository that holds contracts, policies, and blueprints. |
| `platform-contracts-ref` | Input | `v1` | Release of the platform repository to validate against. |
| `gitops-repo` | Input | `genesis-idp/gitops-environments` | GitOps repository to update. |
| `registry` | Input | `acmeplatform.azurecr.io` | Azure Container Registry login server. |
| `azure-environment` | Input | `azure-dev` | GitHub environment in the calling repository that holds the Azure variables. |
| `coverage-summary` | Input | `coverage/coverage-summary.json` | Istanbul coverage summary that `pr-risk` reads. Without it, a code change can't be fast-tracked. |
| `ai-review-model` | Input | `claude-opus-5-5` | Claude model for the AI pre-review. |
| `GITOPS_APP_ID`, `GITOPS_APP_PRIVATE_KEY` | Secret | None | GitHub App that can write to the GitOps repository. |
| `ANTHROPIC_API_KEY` | Secret | None | Optional. Turns on the AI pre-review comment. Pull requests from forks don't receive it. |

The Azure connection settings are GitHub environment variables, not secrets,
because they're identifiers rather than credentials. Jobs that push or apply
read them from the `azure-environment` environment:

| Variable | Used for |
|---|---|
| `AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, `AZURE_SUBSCRIPTION_ID` | `azure/login` and the Terraform `azurerm` provider, through GitHub OIDC. |
| `AZURE_RESOURCE_GROUP`, `AZURE_LOCATION` | Where the blueprint deploys. |
| `TF_STATE_RESOURCE_GROUP`, `TF_STATE_STORAGE_ACCOUNT`, `TF_STATE_CONTAINER` | The `azurerm` remote state backend. Each service and target gets its own state key. |

`3-platform-contracts/terraform/bootstrap/azure` creates the environment, the
variables, and the Entra ID federated credential. Pull request runs don't use
the environment: they build and scan without signing in to Azure.

## Hooks

Hooks let a team add steps without forking the pipeline. The platform decides
where hooks run and what they can reach: a hook can't skip a gate, sign an
image, or use the Azure identity. For an example, see
`1-app-order-processor/.platform/hooks/post-deploy.sh`.

## Releases

Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
release-please reads them and opens a release pull request that updates
`CHANGELOG.md`. Merging it does the following:

1. Tags the release, for example `v1.4.0`.
1. Moves the major tag, `v1`, to the new release, so every service that pins
   `@v1` gets it on the next run.

A breaking change (`feat!:`) releases `v2.0.0` and creates a new `v2` tag.
`v1` doesn't move, so callers upgrade on their own schedule, through Renovate
pull requests. For the deprecation process, see
the operating scenarios in the IDP reference architecture.

## Rulesets

`rulesets/` holds organization rulesets as code:

| File | Applies to | Rules |
|---|---|---|
| `service-default-branch.json` | The default branch of every repository with the custom property `platform-managed: true` | No deletion or force push. Pull requests need one code owner approval, and the `golden-path / validate-contract-and-dockerfile` and `golden-path / build-scan-and-sign` checks must pass. The `platform-break-glass` team can bypass, through a pull request only. |
| `workflow-release-tags.json` | `v*` tags in the workflow and module repositories | Only the bypass actor (the release automation) can create, move, or delete release tags. |
| `chart-release-tags.json` | `app-chart/v*` tags in the platform contracts repository | Only the bypass actor can move or delete a chart release tag, because each environment pins one. |

To apply them, run the following command as an organization owner, replacing
`ORG` and `TEAM`. Add `--dry-run` to print the request bodies instead:

```bash
rulesets/apply-rulesets.sh ORG TEAM
```

A required check that never reports blocks every merge in the organization.
`check-required-checks.sh` prevents that: `make validate` runs it to prove each
required check matches a job that runs on pull requests, and that every
caller workflow names its job `golden-path`.

Organization rulesets are available on GitHub Team and Enterprise Cloud.

## Security model

- The workflow stores no long-lived cloud credentials. It authenticates to
  Azure and to Sigstore with GitHub OIDC. The Entra ID federated credential
  trusts only runs that use the `azure-dev` environment, and the environment
  accepts only the `main` branch.
- The workflow writes to the GitOps repository with a GitHub App token that
  expires after one hour and is scoped to that repository.
- The image signature identifies this workflow, not the calling repository.
  Kyverno admits only images signed by this workflow, so a service can't
  bypass the golden path by signing its own images.
- Services pin the workflow to `@v1`. Renovate proposes upgrades, so platform
  improvements reach every service without copy-paste.
- Every third-party action is pinned to a full commit SHA with a version
  comment. `make validate` fails on an unpinned action, and Renovate proposes
  digest updates for human review.
