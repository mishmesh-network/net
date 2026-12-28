# SPDX-FileCopyrightText: 2026 MishMesh Network contributors
# SPDX-License-Identifier: GPL-3.0-or-later
"""MkDocs hook: add a strict Content-Security-Policy to every page of the docs site.

The policy differs on every page and GitHub Pages cannot send custom HTTP headers, so it goes
into a <meta> element. The other security headers are in docs/_headers (Cloudflare Pages).
Material for MkDocs has a few small inline scripts and styles whose content depends on the
page, so their SHA-256 hashes are calculated for each page. Browsers ignore frame-ancestors,
report-uri and sandbox in <meta>; those need a real header.
"""

import base64
import hashlib
import re

from mkdocs.exceptions import PluginError
from mkdocs.plugins import event_priority

CHARSET = '<meta charset="utf-8">'
# Data blocks such as <script type="application/json"> are not run, so CSP ignores them.
INLINE_SCRIPT = re.compile(r"<script(?![^>]*\s(?:src|type)=)[^>]*>(.*?)</script>", re.DOTALL)
INLINE_STYLE = re.compile(r"<style[^>]*>(.*?)</style>", re.DOTALL)
STYLE_ATTRIBUTE = re.compile(r"<[a-z][^>]*\sstyle=[^>]*>", re.IGNORECASE)


def _hashes(pattern: re.Pattern[str], html: str) -> str:
    digests = {hashlib.sha256(code.encode()).digest() for code in pattern.findall(html)}
    return "".join(f" 'sha256-{base64.b64encode(d).decode()}'" for d in sorted(digests))


def add_csp(html: str, name: str) -> str:
    if html.count(CHARSET) != 1:
        raise PluginError(f"{name}: expected one {CHARSET} to put the CSP after")
    if attribute := STYLE_ATTRIBUTE.search(html):
        raise PluginError(f"{name}: the CSP blocks style attributes, use a class: {attribute[0]}")

    # Mermaid draws its diagrams with inline styles, so only pages with a diagram allow them.
    styles = " 'unsafe-inline'" if 'class="mermaid"' in html else _hashes(INLINE_STYLE, html)
    policy = "; ".join(
        [
            "default-src 'self'",
            f"script-src 'self'{_hashes(INLINE_SCRIPT, html)}",
            f"style-src 'self'{styles}",
            "img-src 'self' data:",
            # The number of stars and forks and the latest release next to the repository link.
            "connect-src 'self' https://api.github.com",
            "object-src 'none'",
            "base-uri 'self'",
            "form-action 'self'",
        ]
    )
    meta = f'<meta http-equiv="Content-Security-Policy" content="{policy}">'
    return html.replace(CHARSET, CHARSET + meta)


# After the privacy plugin (-50), which rewrites links to external files.
@event_priority(-100)
def on_post_page(output, *, page, config):
    return add_csp(output, page.file.src_uri)


@event_priority(-100)
def on_post_template(output, *, template_name, config):
    return add_csp(output, template_name) if template_name.endswith(".html") else output
