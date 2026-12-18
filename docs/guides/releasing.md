# Release checklist

Releases are made by [release-please](https://github.com/googleapis/release-please):
every merge to `main` updates one open pull request `chore(main): release X.Y.Z`;
merging that pull request tags the release, and the **Release** workflow builds and
attaches the MishMesh OS images (`image.yml`). Use this list every time.

## Before merging the release pull request

- [ ] CI on `main` is green: CI, Lab (emulators), Licensing, OS image, Docs site.
- [ ] No open issue labelled [`ci-watchdog`](https://github.com/mishmesh-network/net/issues?q=is%3Aopen+label%3Aci-watchdog)
      (see [Runner watchdog](test-environments.md#runner-watchdog)).
- [ ] The lab runners `mmn-bench-240` and `mmn-bench-241` are Idle or Active under
      Settings → Actions → [Runners](https://github.com/mishmesh-network/net/settings/actions/runners),
      not Offline; no Lab bench job is waiting in the queue.
- [ ] The release pull request's CHANGELOG reads right; no other pull request
      that should be in this release is still open.

## After merging

- [ ] The Release workflow finished and the release has every board's
      `.img.xz`, `.sha256`, `.packages.tsv` and the `platforms.json`.
- [ ] The QEMU boot jobs of the release run passed.
- [ ] **Lab bench** ran on both runners (each job shows a runner name) and reports
      the new version with the smoke test and T0 passed.
- [ ] The web flasher lists the new image (`flash.mishmesh.network`).
- [ ] Within the next hour no `ci-watchdog` issue was opened.
- [ ] The release is announced on Discord, in English in **#welcome** and in Polish
      in **#polski**, each with a link to the changelog (see [Announce the release](#announce-the-release)).

If a step fails, do not publish the release further (no announcement, no stable
channel) until it is fixed; the lab keeps the previous release on rollback.

## Announce the release

Every MishMesh OS release is announced on the mishmesh.network Discord server.
The server keeps **one language per channel**: the main channels are English only,
and each other language has its own channel. So there is one post per language:

| Language | Channel | Webhook secret |
|---|---|---|
| English | **#welcome** | `DISCORD_RELEASES_WEBHOOK` |
| Polish | **#polski** | `DISCORD_RELEASES_WEBHOOK_PL` |

Each post links the GitHub release notes and
[CHANGELOG.md](https://github.com/mishmesh-network/net/blob/main/CHANGELOG.md).

This is automatic. The **Release** workflow calls **Announce release**
(`.github/workflows/announce-release.yml`) after the OS images are attached; if
the image build fails there is no announcement. A release published by hand also
triggers it. The script `.github/scripts/announce_release.py` turns the release
notes into the English post (at most 8 items, Discord's 2000-character limit) and
a short Polish post (the number of changes per kind, or a summary written by a
person). Posts go through Discord webhooks with mentions disabled, so they can
never ping `@everyone`.

To check or repeat an announcement: Actions → **Announce release** → *Run workflow*,
give the tag (e.g. `v0.0.7`), optionally a Polish summary written by a person, and
tick *dry run* to only print the posts in the log.

To add a language (e.g. French in **#francais**): add it to `LANGUAGES` in the
script (title, section names, texts), create its webhook and the secret
`DISCORD_RELEASES_WEBHOOK_FR`, and pass that secret in both workflows.

### One-time setup (server and repository admins)

For each channel in the table:

1. In Discord: the channel → *Edit Channel* → *Integrations* → *Webhooks* →
   *New Webhook*. Name it `MishMesh releases`, keep the channel, *Copy Webhook URL*.
   A webhook can post even in a read-only channel such as **#welcome**; you need the
   *Manage Webhooks* permission to create it.
2. In GitHub: `mishmesh-network/net` → *Settings* → *Secrets and variables* →
   *Actions* → *New repository secret*. Use the secret name from the table, value =
   the webhook URL. Never paste the URL anywhere else; anyone who has it can post.
3. Test: run **Announce release** by hand with the latest tag and *dry run* ticked,
   then without it.

If a secret is missing the workflow only warns and that language is not announced:
post it by hand in the same format, in that language's channel only.

## History rewrite of 2026-12-17

The history of `main` was rewritten on 2026-12-17 (commit authors and messages only; every file tree is unchanged). Rewritten commits have no associated pull requests on GitHub, so release-please could not find the last release on its own and proposed a release covering the whole history. `release-please-config.json` therefore pins `last-release-sha` to the rewritten `v0.0.7` commit. Remove that key in the pull request that follows the next release (`v0.0.8`); from then on release-please finds releases through their merged release pull requests again.
