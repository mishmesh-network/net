# SPDX-License-Identifier: GPL-3.0-or-later
"""Alarm when CI jobs wait for a runner that never comes.

Run by .github/workflows/runner-watch.yml every 15 minutes (stdlib only, no install step).
Three checks, see docs/guides/test-environments.md#monitoring-and-alerts:

1. stuck:    a job of any workflow has been queued or pending for more than MAX_QUEUE_MIN minutes;
2. starved:  the last STARVED_RUNS runs of a workflow in WATCH_WORKFLOWS ended without any job ever
             getting a runner (a newer run cancels the pending one, so check 1 alone never fires);
3. offline:  with RUNNER_ADMIN_TOKEN (optional, needs "Administration: read"), a label in
             REQUIRED_LABELS has no online runner.

Findings go into one open issue labelled ALERT_LABEL (created, updated with a comment when the set of
problems changes, closed when all checks pass). DISCORD_WEBHOOK (optional secret) gets the same text.
"""

from __future__ import annotations

import contextlib
import json
import os
import sys
import urllib.error
import urllib.request
from dataclasses import dataclass
from datetime import datetime, timezone

API = os.environ.get("GITHUB_API_URL", "https://api.github.com")
TITLE = "CI alert: jobs waiting for a runner"
MARK = "<!-- runner-watch -->"


@dataclass(frozen=True)
class Finding:
    key: str  # stable id, used to decide whether to comment again
    text: str


def ts(s: str | None) -> datetime | None:
    return datetime.fromisoformat(s.replace("Z", "+00:00")) if s else None


def stuck_jobs(jobs: list[dict], now: datetime, max_min: int) -> list[Finding]:
    """Jobs still waiting for a runner after max_min minutes."""
    out = []
    for j in jobs:
        if j.get("status") not in ("queued", "pending") or j.get("runner_name"):
            continue
        created = ts(j.get("created_at"))
        if created is None:
            continue
        age = int((now - created).total_seconds() // 60)
        if age >= max_min:
            labels = ",".join(j.get("labels") or [])
            out.append(
                Finding(
                    f"stuck:{labels}",
                    f"Job [{j.get('name')}]({j.get('html_url')}) has waited {age} min for a runner "
                    f"with labels `{labels}`.",
                )
            )
    return out


def never_ran(jobs: list[dict]) -> bool:
    """True when a finished run had jobs and none of them ever got a runner."""
    real = [j for j in jobs if j.get("conclusion") != "skipped"]
    return bool(real) and all(not j.get("runner_name") for j in real)


def starved(workflow: str, runs: list[tuple[dict, list[dict]]], limit: int) -> list[Finding]:
    """runs: newest first, (run, jobs). Counts the newest finished runs that never got a runner."""
    count, oldest, labels = 0, None, set()
    for run, jobs in runs:
        if run.get("conclusion") == "skipped" or run.get("status") != "completed":
            continue
        if not never_ran(jobs):
            break
        count += 1
        oldest = run.get("created_at")
        for j in jobs:
            labels.update(j.get("labels") or [])
    if count < limit:
        return []
    return [
        Finding(
            f"starved:{workflow}",
            f"Workflow `{workflow}`: the last {count} runs (since {oldest}) ended without any job "
            f"reaching a runner (labels `{','.join(sorted(labels))}`).",
        )
    ]


def offline(runners: list[dict], required: list[str]) -> list[Finding]:
    out = []
    for label in required:
        ok = [r for r in runners if r.get("status") == "online" and label in {x["name"] for x in r["labels"]}]
        if not ok:
            seen = [
                f"{r['name']} ({r.get('status')})"
                for r in runners
                if label in {x["name"] for x in r["labels"]}
            ]
            out.append(
                Finding(
                    f"offline:{label}",
                    f"No online runner with label `{label}`"
                    + (f": {', '.join(seen)}." if seen else " (none registered)."),
                )
            )
    return out


def body(findings: list[Finding], now: datetime) -> str:
    lines = [MARK, f"Checked {now:%Y-%m-%d %H:%M} UTC by `runner-watch.yml`.", ""]
    lines += [f"- {f.text}" for f in findings]
    lines += [
        "",
        "What to do: [docs/guides/test-environments.md, Monitoring and alerts]"
        "(https://github.com/mishmesh-network/net/blob/main/docs/guides/test-environments.md"
        "#monitoring-and-alerts). This issue closes by itself when the checks pass.",
        "",
        "Keys: " + " ".join(sorted(f.key for f in findings)),
    ]
    return "\n".join(lines)


def keys_of(text: str) -> set[str]:
    for line in text.splitlines():
        if line.startswith("Keys: "):
            return set(line[6:].split())
    return set()


class GitHub:
    def __init__(self, repo: str, token: str) -> None:
        self.repo, self.token = repo, token

    def call(self, method: str, path: str, data: dict | None = None, token: str | None = None):
        url = path if path.startswith("http") else f"{API}/repos/{self.repo}/{path}"
        req = urllib.request.Request(url, method=method, data=json.dumps(data).encode() if data else None)
        req.add_header("Authorization", f"Bearer {token or self.token}")
        req.add_header("Accept", "application/vnd.github+json")
        req.add_header("X-GitHub-Api-Version", "2022-11-28")
        with urllib.request.urlopen(req, timeout=30) as r:
            raw = r.read()
            return json.loads(raw) if raw else None

    def jobs(self, run_id: int) -> list[dict]:
        return self.call("GET", f"actions/runs/{run_id}/jobs?per_page=100")["jobs"]


def collect(gh: GitHub, env: dict[str, str], now: datetime) -> list[Finding]:
    max_min = int(env.get("MAX_QUEUE_MIN", "30"))
    findings: list[Finding] = []
    for status in ("queued", "pending"):
        for run in gh.call("GET", f"actions/runs?status={status}&per_page=50")["workflow_runs"]:
            findings += stuck_jobs(gh.jobs(run["id"]), now, max_min)
    for wf in filter(None, env.get("WATCH_WORKFLOWS", "lab-bench.yml").split(",")):
        runs = gh.call("GET", f"actions/workflows/{wf}/runs?per_page=10")["workflow_runs"]
        findings += starved(wf, [(r, gh.jobs(r["id"])) for r in runs], int(env.get("STARVED_RUNS", "2")))
    admin = env.get("RUNNER_ADMIN_TOKEN")
    required = list(filter(None, env.get("REQUIRED_LABELS", "").split(",")))
    if admin and required:
        runners = gh.call("GET", "actions/runners?per_page=100", token=admin)["runners"]
        findings += offline(runners, required)
    seen, unique = set(), []
    for f in findings:  # one line per key
        if f.key not in seen:
            seen.add(f.key)
            unique.append(f)
    return unique


def discord(url: str, text: str) -> None:
    req = urllib.request.Request(url, method="POST", data=json.dumps({"content": text[:1900]}).encode())
    req.add_header("Content-Type", "application/json")
    req.add_header("User-Agent", "mishmesh-runner-watch")
    try:
        urllib.request.urlopen(req, timeout=15).close()
    except urllib.error.URLError as e:
        print(f"::warning::Discord webhook failed: {e}")


def report(gh: GitHub, env: dict[str, str], findings: list[Finding], now: datetime) -> str:
    """Open, update or close the alert issue. Returns what happened."""
    label = env.get("ALERT_LABEL", "ci-alert")
    issues = gh.call("GET", f"issues?state=open&labels={label}&per_page=10")
    issue = next((i for i in issues if MARK in (i.get("body") or "")), None)
    hook = env.get("DISCORD_WEBHOOK")
    if not findings:
        if issue:
            gh.call("POST", f"issues/{issue['number']}/comments", {"body": "All checks pass again. Closing."})
            gh.call("PATCH", f"issues/{issue['number']}", {"state": "closed", "state_reason": "completed"})
            if hook:
                discord(hook, f"CI runners OK again, closed #{issue['number']}.")
            return f"closed #{issue['number']}"
        return "ok"
    text = body(findings, now)
    new_keys = {f.key for f in findings}
    if issue is None:
        assignees = list(filter(None, env.get("ALERT_ASSIGNEES", "").split(",")))
        with contextlib.suppress(urllib.error.HTTPError):  # the label may exist already
            gh.call("POST", "labels", {"name": label, "color": "b60205", "description": "Automatic CI alert"})
        made = gh.call(
            "POST",
            "issues",
            {"title": TITLE, "body": text, "labels": [label, "area: lab"], "assignees": assignees},
        )
        if hook:
            discord(hook, f"{TITLE}: {made['html_url']}\n" + "\n".join(f"- {f.text}" for f in findings))
        return f"opened #{made['number']}"
    old_keys = keys_of(issue.get("body") or "")
    gh.call("PATCH", f"issues/{issue['number']}", {"body": text})
    if new_keys != old_keys:
        gh.call("POST", f"issues/{issue['number']}/comments", {"body": "The problems changed:\n\n" + text})
        if hook:
            discord(hook, f"{TITLE} (changed): {issue['html_url']}")
        return f"updated #{issue['number']} (changed)"
    return f"updated #{issue['number']}"


def main() -> int:
    env = dict(os.environ)
    now = datetime.now(timezone.utc)
    gh = GitHub(env["GITHUB_REPOSITORY"], env["GITHUB_TOKEN"])
    findings = collect(gh, env, now)
    for f in findings:
        print(f"::warning::{f.text}")
    result = "dry run" if env.get("DRY_RUN") == "1" else report(gh, env, findings, now)
    summary = env.get("GITHUB_STEP_SUMMARY")
    if summary:
        with open(summary, "a") as fh:
            fh.write(f"### Runner watch: {len(findings)} problem(s), {result}\n\n")
            fh.writelines(f"- {f.text}\n" for f in findings)
    print(result)
    return 0


if __name__ == "__main__":
    sys.exit(main())
