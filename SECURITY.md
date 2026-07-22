# Security Policy

TesAPI Sync is currently a development preview. Do not expose it to production
workspaces until the proof-of-possession credential phase and an external
security review are complete.

## Current Boundaries

- Enrollment links are short-lived, one-time credentials carried in URL fragments.
- Device bearer credentials are stored only as SHA-256 hashes by the server.
- Credentials are scoped to one workspace and revoked with the device membership.
- All non-local deployments require HTTPS.
- Entity payloads are schema-limited and reject obvious literal credentials.
- Local environment secrets, request history, and session state are not sync entities.

The development API currently uses revocable bearer credentials. A stolen bearer
credential can be replayed until it expires or is revoked. Device-bound
proof-of-possession remains required before a production release.

## Reporting

Do not open public issues containing credentials, enrollment links, private API
definitions, or exploit details. Contact the repository owner privately through
GitHub before publishing a vulnerability.

