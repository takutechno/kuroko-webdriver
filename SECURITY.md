# Security Policy

日本語: [SECURITY.ja.md](SECURITY.ja.md)

## Supported versions

This repository is currently in beta. Security fixes are applied on the latest `main` branch first.

## Security model and operational limits

- `kwd start` creates a dedicated Chrome profile and binds DevTools to `127.0.0.1:9222`. Do not expose that port through SSH forwarding, container port publishing, or a network proxy.
- The dedicated profile can retain cookies and site data. Do not use it for personal browsing or accounts that contain information you would not intentionally provide to the connected agent.
- The OpenClaw bridge and Codex MCP server allow navigation and read tools by default. `click` and `type` require the explicit `KWD_OPENCLAW_ALLOW_ACTIONS=true` opt-in. Navigation can still trigger server-side effects on sites that misuse GET requests, so keep normal MCP tool approvals enabled.
- Bridge responses omit local executable paths, command arguments, and capture paths. Captures and their budget state are stored with owner-only permissions. Treat capture images as sensitive page content and remove them when no longer needed.
- `KWD_BIN`, `KWD_OPENCLAW_CAPTURE_DIR`, and bridge allow/deny environment variables are local trusted configuration. Do not set them from untrusted prompts, web pages, or repository content.

## Supported environments

The beta release supports local, single-user development environments. Multi-user hosts and remotely shared DevTools instances are out of scope.

## Reporting a vulnerability

- For non-sensitive problems, open a GitHub Issue
- For potential security vulnerabilities, use GitHub Security Advisories / private vulnerability reporting if it is enabled for the repository
- If private reporting is not available yet, contact the maintainer through GitHub before public disclosure and avoid posting exploit details in public threads

Please include:

- A short description of the issue
- The affected command or workflow
- Reproduction steps
- Expected impact
- Any suggested mitigation

## Disclosure expectations

- Do not publish exploit details before the maintainer has had a reasonable chance to investigate and respond
- Avoid opening a public issue for secrets exposure, arbitrary file access, or command injection concerns
