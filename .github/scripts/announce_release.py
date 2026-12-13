#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Announce a MishMesh OS release on Discord, one post per language (announce-release.yml).

The Discord server keeps one language per channel: the main channels (#welcome
included) are English only, and every other language has its own channel.
Reads the GitHub Release of TAG and turns its release-please notes into:
- an English post, sent to the webhook in DISCORD_RELEASES_WEBHOOK (#welcome);
- a post in each other language in LANGUAGES, sent to the webhook in
  DISCORD_RELEASES_WEBHOOK_<LANG> (e.g. DISCORD_RELEASES_WEBHOOK_PL -> #polski).
A language whose webhook is not set is skipped. Every post links the release notes
and CHANGELOG.md. Mentions are disabled, so a post can never ping @everyone or a role.

Standard library only.
Usage: GITHUB_TOKEN=... GITHUB_REPOSITORY=owner/repo DISCORD_RELEASES_WEBHOOK=... \
       DISCORD_RELEASES_WEBHOOK_PL=... \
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

# release-please section headings -> English label
SECTIONS = {
    "features": "New",
    "bug fixes": "Fixes",
    "performance improvements": "Faster",
    "reverts": "Reverted",
    "documentation": "Docs",
}

# Other languages, each posted to its own channel. The automatic text only counts
# the changes per section (the change list itself stays English, in the release
# notes); a person can replace it with a written summary (--pl etc.).
# To add a language: add an entry here, a webhook secret
# DISCORD_RELEASES_WEBHOOK_<CODE> and an input in announce-release.yml.
LANGUAGES = {
    "pl": {
        "title": "🚀 **MM OS v{version} już jest**",
        "sections": {
            "features": "nowości",
            "bug fixes": "poprawki",
            "performance improvements": "przyspieszenia",
            "reverts": "wycofane zmiany",
            "documentation": "dokumentacja",
        },
        "counts": "W tej wersji: {counts}. Pełna lista zmian (po angielsku) jest w informacjach o wydaniu.",
        "empty": "Wydanie porządkowe, szczegóły w informacjach o wydaniu.",
        "links": "Informacje o wydaniu: <{release}>\nLista zmian: <{changelog}>",
    },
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


def _urls(repo: str, tag: str) -> tuple[str, str]:
    return (f"https://github.com/{repo}/releases/tag/{tag}",
            f"https://github.com/{repo}/blob/main/CHANGELOG.md")


def build_message(repo: str, tag: str, notes: str) -> str:
    """The English post for #welcome."""
    version = tag.lstrip("v")
    release_url, changelog_url = _urls(repo, tag)
    sections = parse_notes(notes)

    en_lines, shown = [], 0
    for heading, items in sections:
        en_label = SECTIONS.get(heading.lower(), heading)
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

    parts = [
        f"🚀 **MM OS v{version} is out**",
        "\n".join(en_lines),
        f"Release notes: <{release_url}>\nChangelog: <{changelog_url}>",
    ]
    message = "\n\n".join(parts)
    # Drop list items from the end until it fits; the links always stay.
    while len(message) > DISCORD_LIMIT and len(en_lines) > 1:
        en_lines.pop(-2 if en_lines[-1].startswith("• …") else -1)
        parts[1] = "\n".join(en_lines + ["• …more in the release notes"])
        message = "\n\n".join(parts)
    return message[:DISCORD_LIMIT]


def build_translated(lang: str, repo: str, tag: str, notes: str, summary: str = "") -> str:
    """The post for one language in LANGUAGES: a summary written by a person, or change counts."""
    t = LANGUAGES[lang]
    release_url, changelog_url = _urls(repo, tag)
    if summary.strip():
        body = summary.strip()
    else:
        counts = [f"{t['sections'].get(h.lower(), h.lower())}: {len(items)}" for h, items in parse_notes(notes)]
        body = t["counts"].format(counts=", ".join(counts)) if counts else t["empty"]
    links = t["links"].format(release=release_url, changelog=changelog_url)
    title = t["title"].format(version=tag.lstrip("v"))
    room = DISCORD_LIMIT - len(title) - len(links) - 4
    return "\n\n".join([title, body[:room], links])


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
    ap.add_argument("--pl", default="", help="optional Polish summary written by a person (#polski post)")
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

    posts = [("en", "DISCORD_RELEASES_WEBHOOK", build_message(repo, args.tag, notes))]
    summaries = {"pl": args.pl}
    for lang in LANGUAGES:
        posts.append((lang, f"DISCORD_RELEASES_WEBHOOK_{lang.upper()}",
                      build_translated(lang, repo, args.tag, notes, summaries.get(lang, ""))))

    for lang, secret, message in posts:
        print(f"--- {lang} -> {secret} ({len(message)} characters) ---\n{message}\n")
    if args.dry_run:
        return
    for lang, secret, message in posts:
        webhook = os.environ.get(secret, "").strip()
        if not webhook:
            print(f"::warning::{secret} is not set; the {lang} announcement was not posted. "
                  "See docs/guides/releasing.md#announce-the-release.")
            continue
        post_discord(webhook, message)


if __name__ == "__main__":
    main()
