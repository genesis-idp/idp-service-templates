# Security policy

## Report a vulnerability

Report vulnerabilities privately through GitHub's private vulnerability
reporting: on this repository's **Security** tab, click **Report a
vulnerability**. Don't open a public issue for a security problem.

Expect an acknowledgment within seven days. This is a reference
implementation maintained by one person, so there is no formal response time
beyond that.

## Scope

In scope:

- The workflows, scripts, and configuration in this repository, where a flaw
  would let a non-compliant change pass a check or reach production without
  the required review.
- Supply-chain issues, such as an unpinned action or an unverified download.

Out of scope:

- The placeholder company `acme`, its registry, and placeholder IDs. They
  aren't real resources.

## What the repository never holds

- No credentials, tokens, or keys. Cloud access in CI comes only from an
  OpenID Connect (OIDC) federated credential.
- No real tenant, subscription, or client IDs. They live in GitHub environment
  variables.
