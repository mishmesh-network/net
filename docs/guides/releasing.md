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
- [ ] The release is announced in Discord **#welcome** in English and Polish with a
      link to the changelog (see [Announce the release](#announce-the-release)).

If a step fails, do not publish the release further (no announcement, no stable
channel) until it is fixed; the lab keeps the previous release on rollback.

## Announce the release

Every MishMesh OS release is announced in the Discord channel **#welcome** of the
mishmesh.network server: a short English part, a short Polish part, and links to
the GitHub release notes and [CHANGELOG.md](https://github.com/mishmesh-network/net/blob/main/CHANGELOG.md).

This is automatic. The **Release** workflow calls **Announce release**
(`.github/workflows/announce-release.yml`) after the OS images are attached; if
the image build fails there is no announcement. A release published by hand also
triggers it. The script `.github/scripts/announce_release.py` turns the release
notes into the post (at most 8 items, Discord's 2000-character limit) and sends it
through a Discord webhook with mentions disabled, so it can never ping `@everyone`.

To check or repeat an announcement: Actions → **Announce release** → *Run workflow*,
give the tag (e.g. `v0.0.7`), optionally a Polish summary written by a person, and
tick *dry run* to only print the post in the log.

### One-time setup (server and repository admins)

1. In Discord: **#welcome** → *Edit Channel* → *Integrations* → *Webhooks* →
   *New Webhook*. Name it `MishMesh releases`, keep the channel **#welcome**,
   *Copy Webhook URL*. A webhook can post even though **#welcome** is read-only
   for `@everyone`; you need the *Manage Webhooks* permission to create it.
2. In GitHub: `mishmesh-network/net` → *Settings* → *Secrets and variables* →
   *Actions* → *New repository secret*. Name `DISCORD_RELEASES_WEBHOOK`, value =
   the webhook URL. Never paste the URL anywhere else; anyone who has it can post.
3. Test: run **Announce release** by hand with the latest tag and *dry run* ticked,
   then without it.

If the secret is missing the workflow only warns and the release is not announced:
post it by hand in the same format.
