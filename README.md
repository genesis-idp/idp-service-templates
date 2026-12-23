# IDP service templates

The service starters and the reusable GitHub Actions workflows of a reference
internal developer platform (IDP). Service repositories call these workflows
instead of keeping their own pipelines.

This repository is published from the IDP reference architecture, where the
platform contracts, policies, and Helm chart live. Some files mention that
repository's directories, such as `3-platform-contracts/`.

## Contents

| Path | What it is |
|---|---|
| `.github/workflows/golden-path-container.yml` | The golden path pipeline: contract checks, build, scan, sign, infrastructure, and the GitOps update. See [the workflow reference](docs/golden-path-container.md). |
| `.github/workflows/service-smoke.yml` | A smoke test that needs no cloud access: test, build the image, check that it runs as non-root, probe its health endpoint, and stop it cleanly. |
| `.github/workflows/release.yml` | release-please automation that tags releases and moves the major tag. |
| `.github/workflows/ci.yml` | This repository's own checks: actionlint, ShellCheck, and syntax. |
| `rulesets/` | Organization rulesets as code, and the check that their required checks exist. |
| `templates/` | One starter per runtime, and the shared GitOps overlay. See [the template guide](templates/README.md). |

## Call a workflow

Pin each call to the full commit SHA of a release, with the tag in a comment:

```yaml
jobs:
  smoke:
    permissions:
      contents: read
    uses: genesis-idp/idp-service-templates/.github/workflows/service-smoke.yml@FULL_COMMIT_SHA # vX.Y.Z
```

Replace `FULL_COMMIT_SHA` with the commit that the release tag points to, and
`vX.Y.Z` with that tag. Any repository can call a workflow from this public
repository, if its organization's Actions policy allows public reusable
workflows.

## Ownership

`@genesis-idp/idp-platform` owns this repository. The default branch requires a pull
request and one code-owner approval.

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).
