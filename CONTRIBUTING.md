# Contributing

This repository is part of a reference internal developer platform (IDP). It
was extracted from the IDP reference architecture, where the design decisions
are recorded. Issues and pull requests are welcome, especially ones that fix
an inaccuracy or a check that lets bad input through.

## Before you open a pull request

1. Run the checks in `.github/workflows/ci.yml` locally where you can. CI runs
   the same checks on every pull request.
1. Get an approval from the code owners in `.github/CODEOWNERS`. The default
   branch requires one.

## Conventions

- **Commits:** [Conventional Commits](https://www.conventionalcommits.org/)
  subjects, such as `feat:`, `fix:`, `docs:`, and `ci:`.
- **Docs:** the
  [Google developer documentation style guide](https://developers.google.com/style).
- **Names:** keep the neutral placeholder company `acme` in examples. Never
  commit a real company name, tenant ID, subscription ID, or credential.
- **Actions:** pin every third-party action to a full commit SHA with a
  version comment.

## License

By contributing, you agree that your contributions are licensed under the
license in this repository's `LICENSE` file.
