# Project Operations

日本語: [operations.ja.md](operations.ja.md)

This document defines how the source-only beta is maintained and released while development remains in a private canonical repository.

## Public identity and distribution

- The public owner and repository are `takutechno` and `github.com/takutechno/kuroko-webdriver`.
- Real names, personal email addresses, affiliations, personal domains, local paths, and unrelated account names are private by default and must not appear in exports.
- Public release commits and tags use `Kuroko WebDriver <noreply@github.com>` unless a deliberately public maintainer identity is approved later.
- The beta distribution channel is the public GitHub repository plus source tags such as `v0.1.0-beta.4`. GitHub Release binaries, npm, Homebrew, containers, and other package registries are out of scope.

## Repository model

- The private repository is the canonical development and archival source.
- The official public repository is a separate checkout containing only the exporter output. Private Git history, branches, Actions artifacts, agent rules, plans, and release tooling are never copied.
- The first public commit is created without private history. Later public updates are ordinary export commits so users can review changes between beta versions.
- Because the official public name is also used by the Go module, the private GitHub repository must use a different private-only name before the public repository is created. Never change the existing private repository directly to public visibility.

## Change and contribution flow

1. Implement and verify changes in the private canonical repository, then commit a clean source tree.
2. Run the exporter with an explicit `--target staging` or `--target public`; it accepts only manifest-classified files from the selected commit.
3. Review the exported diff and run the release checks in that tree.
4. An agent may create a public branch and pull request by default. It may merge, tag, rename a repository, or change repository settings only inside a bounded operation that a human explicitly approves in advance. The approval must name the target repository, branch or tag, and settings; otherwise a human performs the action.
5. For a public pull request, reproduce or apply the accepted change in the private canonical repository, regenerate the export, and merge only when the exported tree matches the reviewed PR head. Otherwise, replace it with a maintainer export PR and credit the contributor.

This keeps the private canonical tree and public release tree aligned without exposing private commit metadata.

## Public repository safeguards

- `main` accepts changes through pull requests with the public CI check required; force pushes and branch or tag deletion are blocked.
- Public workflows keep read-only permissions and must not expose secrets to pull requests from external contributors.
- Enable Dependabot alerts and security updates, secret scanning and push protection, and private vulnerability reporting when the repository is created.

## Release gate

Before every beta tag:

- run the private repository's required rule validation and its Docker-first full test entrypoint;
- run the exporter regression test and require its manifest, private-path, identifier, and forbidden-text audits to pass;
- inspect the exported diff and scan it for secrets, personal identifiers, local paths, private scripts, and private planning references;
- run the Node plugin tests, Docker test target, and macOS arm64 build from the exported snapshot;
- run `npm audit` and a Go vulnerability check against dependency metadata;
- verify a fresh clone of the proposed public commit and tag;
- confirm README limitations, changelog version, and benchmark claims match the evidence.

A failed security, privacy, build, or test check blocks release. A benchmark regression blocks only the affected cost or token claim unless it also causes functional failure.

## External advisory checks

Dependency names, module names, versions, and checksums may be sent to npm, the Go vulnerability database, and GitHub Advisory services. Source files, captures, prompts, credentials, environment variables, and secrets must not be sent. Record the tool, date, and result for each release. Adding another external analysis service requires an explicit maintainer decision first.

## Maintenance cadence

- Review dependency and advisory status before each release and at least monthly while the beta is active.
- Re-run the deterministic functional and payload benchmarks for behavior that changes browser reading, targeting, or capture output.
- Re-run the paid 30-pair model evaluation when the model, pricing, protocol, or core optimization changes, not for documentation-only releases.
- Review Chrome, Go, Node.js, and integration compatibility before each beta tag.
- Keep only claims backed by reproducible records in `docs/benchmarks/`.
- Use a public-repository-only credential for agent-created branches and pull requests. Do not grant agents merge, tag, repository administration, or secret-management permission by default. A temporary elevation requires explicit human approval for one bounded operation, interactive human authentication, and no persistent credential change.

These are maintenance targets, not a service-level guarantee.

## Security response and recovery

- Treat suspected secret or personal-data exposure as an incident. Stop publishing, revoke or rotate affected credentials, and preserve private evidence for investigation.
- Removing a commit, tag, or repository does not guarantee deletion from clones, caches, or forks. Do not rely on history rewriting as the primary protection.
- Publish a security fix on the latest `main` first. Use GitHub private vulnerability reporting for sensitive reports when available.
- If a release is functionally broken but contains no sensitive data, fix forward with a new beta tag. Do not silently replace an existing tag.
