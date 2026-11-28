# Security policy

## Scope

This repository contains both the Vue dashboard and the Go service that
performs privileged host management. emobox can read and replace the sing-box
configuration, manage subscriptions, change eBPF policy, and control the
sing-box systemd unit. A compromise of the panel therefore has host-level
impact when the service runs with elevated privileges.

## Deployment guidance

- The default listener is `127.0.0.1:9096`. Keep it loopback-only unless
  remote access is deliberately designed and protected by a trusted
  authenticated reverse proxy/firewall.
- Every `/api/*` route except `GET /api/ping` requires the panel token. The
  token is accepted through `X-Panel-Token` and the legacy `panel_token`
  cookie. Do not treat the unauthenticated ping route as proof that privileged
  operations are reachable.
- Do not publish the panel port directly to an untrusted network. The token
  is a bearer credential: anyone who obtains it can invoke the management API.
- Store `PANEL_TOKEN` and the state directory as secrets. The state directory
  is restricted to mode `0700`; the token file is created with mode `0600` and
  symlink token paths are rejected.
- sing-box configuration and backups may contain API secrets, subscription
  credentials and outbound passwords. New backups are stored in a directory
  with mode `0700` and files with mode `0600`; config replacement also
  removes group/other permissions.
- Use a trusted local browser profile. The panel's authentication token is
  available to frontend JavaScript when entered into the dashboard, so an XSS
  or malicious browser extension can act with the user's panel privileges.

## Subscription fetching

Subscription URLs are fetched by the Go service, not by the browser. The
fetcher limits response bodies to 8 MiB, applies a request timeout, accepts
HTTP/HTTPS only, rejects loopback, link-local, multicast and CGNAT metadata
addresses, and revalidates each redirect (including scheme and redirect count).
Direct connections pin the validated DNS result. An explicitly configured
loopback proxy is allowed, but proxy-mediated destination resolution remains a
trusted network boundary because the proxy may resolve the destination itself. Do not use arbitrary
untrusted subscription URLs or treat this feature as a general-purpose URL
fetcher.
Only add subscription URLs from sources you trust.

All API request bodies, including profile uploads, are limited to 16 MiB.
Oversized requests are rejected with HTTP 413 before application-level parsing.

## Configuration writes

Config apply runs sing-box validation before writing. The live file is replaced
using a temporary file in the same directory, synced and renamed atomically;
when reload/restart health checks fail, the previous content is restored.
Backups are recovery points, not a substitute for an independent backup of
the host's configuration and state.

## Reporting a vulnerability

Please report security issues privately through GitHub Security Advisories:

<https://github.com/emoeem/emobox/security/advisories>

Do not publish real tokens, secrets, complete production configs, node details,
or subscription URLs in public issues. Include the affected commit/version,
reproduction steps, expected impact and sanitized logs where possible.

## Limitations

This is a personal-maintained project without an SLA. The dashboard lock screen
is a convenience feature, not a security boundary against same-user processes,
browser extensions or XSS. Exposing the listener beyond loopback requires a
separate threat review; it is not made safe merely by changing the bind address.
