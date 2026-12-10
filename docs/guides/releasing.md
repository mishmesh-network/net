# Release checklist

Releases are made by [release-please](https://github.com/googleapis/release-please):
every merge to `main` updates one open pull request `chore(main): release X.Y.Z`;
merging that pull request tags the release, and the **Release** workflow builds and
attaches the MishMesh OS images (`image.yml`). Use this list every time.

## Before merging the release pull request

- [ ] CI on `main` is green: CI, Lab (emulators), Licensing, OS image, Docs site.
- [ ] No open issue labelled [`ci-alert`](https://github.com/mishmesh-network/net/issues?q=is%3Aopen+label%3Aci-alert)
      (see [Monitoring and alerts](test-environments.md#monitoring-and-alerts)).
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
- [ ] Within the next hour no `ci-alert` issue was opened.

If a step fails, do not publish the release further (no announcement, no stable
channel) until it is fixed; the lab keeps the previous release on rollback.
