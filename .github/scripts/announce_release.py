#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Announce a MishMesh OS release in the Discord #welcome channel (announce-release.yml).

Reads the GitHub Release of TAG, turns its release-please notes into one short
English + Polish post with links to the release notes and CHANGELOG.md, and sends it
to the Discord webhook in DISCORD_RELEASES_WEBHOOK. Mentions are disabled, so the
post can never ping @everyone or a role.

Standard library only.
Usage: GITHUB_TOKEN=... GITHUB_REPOSITORY=owner/repo DISCORD_RELEASES_WEBHOOK=... \
       announce_release.py --tag v0.0.7 [--pl "Krótki opis po polsku"] [--dry-run]
       announce_release.py --notes-file notes.md --tag v0.0.7 --dry-run   (offline test)
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys
import urllib.error
import urllib.request

API = "https://api.github.com"
DISCORD_LIMIT = 2000  # characters in one Discord message
MAX_ITEMS = 8

# release-please section headings -> (English label, Polish label)
SECTIONS = {
    "features": ("New", "nowości"),
    "bug fixes": ("Fixes", "poprawki"),
    "performance improvements": ("Faster", "przyspieszenia"),
    "reverts": ("Reverted", "wycofane zmiany"),
    "documentation": ("Docs", "dokumentacja"),
}

BULLET = re.compile(r"^\s*[*-]\s+(.*)$")
COMMIT_LINK = re.compile(r"\s*\(\[[0-9a-f]{6,40}\]\([^)]*\)\)")
ISSUE_LINK = re.compile(r",?\s*closes\s+\[#\d+\]\([^)]*\)", re.I)
MD_LINK = re.compile(r"\[([^\]]+)\]\([^)]*\)")


def parse_notes(body: str) -> list[tuple[str, list[str]]]:
    """Return [(section heading, [items])] from release-please notes, items cleaned and de-duplicated."""
    sections: list[tuple[str, list[str]]] = []
    current: list[str] | None = None
    for line in body.splitlines():
        if line.startswith("### "):
            current = []
            sections.append((line[4:].strip(), current))
            continue
        m = BULLET.match(line)
        if m and current is not None:
            text = COMMIT_LINK.sub("", m.group(1))
            text = ISSUE_LINK.sub("", text)
            text = MD_LINK.sub(r"\1", text).replace("**", "").strip()
            if text and text not in current:
                current.append(text)
    return [(h, items) for h, items in sections if items]


def build_message(repo: str, tag: str, notes: str, pl_summary: str = "") -> str:
    version = tag.lstrip("v")
    release_url = f"https://github.com/{repo}/releases/tag/{tag}"
    changelog_url = f"https://github.com/{repo}/blob/main/CHANGELOG.md"
    sections = parse_notes(notes)

    en_lines, pl_counts, shown = [], [], 0
    for heading, items in sections:
        en_label, pl_label = SECTIONS.get(heading.lower(), (heading, heading.lower()))
        pl_counts.append(f"{pl_label}: {len(items)}")
        for item in items:
            if shown >= MAX_ITEMS:
                break
            en_lines.append(f"• {en_label}: {item}")
            shown += 1
    total = sum(len(items) for _, items in sections)
    if total > shown:
        en_lines.append(f"• …and {total - shown} more in the release notes")
    if not en_lines:
        en_lines.append("• Maintenance release, see the release notes.")

    if pl_summary.strip():
        pl_body = pl_summary.strip()
    elif pl_counts:
        pl_body = "W tej wersji: " + ", ".join(pl_counts) + ". Lista zmian (po angielsku) jest wyżej i w informacjach o wydaniu."
    else:
        pl_body = "Wydanie porządkowe, szczegóły w informacjach o wydaniu."

    parts = [
        f"🚀 **MM OS v{version} is out**",
        "\n".join(en_lines),
        f"Release notes: <{release_url}>\nChangelog: <{changelog_url}>",
        f"🇵🇱 **MM OS v{version} już jest**",
        pl_body,
        f"Informacje o wydaniu: <{release_url}>\nLista zmian: <{changelog_url}>",
    ]
    message = "\n\n".join(parts)
    if len(message) > DISCORD_LIMIT:
        # Drop list items from the end until it fits; links and the Polish part always stay.
        while len(message) > DISCORD_LIMIT and len(en_lines) > 1:
            en_lines.pop(-2 if en_lines[-1].startswith("• …") else -1)
            parts[1] = "\n".join(en_lines + ["• …more in the release notes"])
            message = "\n\n".join(parts)
    return message[:DISCORD_LIMIT]


def github_release(repo: str, tag: str, token: str) -> dict:
    req = urllib.request.Request(f"{API}/repos/{repo}/releases/tags/{tag}")
    req.add_header("Accept", "application/vnd.github+json")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    with urllib.request.urlopen(req, timeout=30) as resp:
        return json.load(resp)


def post_discord(webhook: str, content: str) -> None:
    payload = json.dumps(
        {"content": content, "username": "MishMesh releases", "allowed_mentions": {"parse": []}}
    ).encode()
    req = urllib.request.Request(webhook + ("&" if "?" in webhook else "?") + "wait=true", data=payload, method="POST")
    req.add_header("Content-Type", "application/json")
    req.add_header("User-Agent", "mishmesh-release-announcer (https://github.com/mishmesh-network/net)")
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            msg = json.load(resp)
            print(f"Posted Discord message {msg.get('id')} in channel {msg.get('channel_id')}")
    except urllib.error.HTTPError as err:
        sys.exit(f"Discord webhook failed: HTTP {err.code} {err.read()[:300]!r}")


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--tag", required=True, help="release tag, e.g. v0.0.7")
    ap.add_argument("--pl", default="", help="optional Polish summary written by a person")
    ap.add_argument("--notes-file", help="read release notes from this file instead of the GitHub API")
    ap.add_argument("--dry-run", action="store_true", help="print the post, do not send it")
    args = ap.parse_args()

    repo = os.environ.get("GITHUB_REPOSITORY", "mishmesh-network/net")
    if args.notes_file:
        with open(args.notes_file, encoding="utf-8") as fh:
            notes = fh.read()
    else:
        release = github_release(repo, args.tag, os.environ.get("GITHUB_TOKEN", ""))
        if release.get("draft"):
            sys.exit(f"{args.tag} is a draft release; not announcing it")
        notes = release.get("body") or ""

    message = build_message(repo, args.tag, notes, args.pl)
    print(message)
    print(f"\n({len(message)} characters)")
    if args.dry_run:
        return
    webhook = os.environ.get("DISCORD_RELEASES_WEBHOOK", "").strip()
    if not webhook:
        print("::warning::DISCORD_RELEASES_WEBHOOK is not set; the release was not announced on Discord. "
              "See docs/guides/releasing.md#announce-the-release.")
        return
    post_discord(webhook, message)


if __name__ == "__main__":
    main()
