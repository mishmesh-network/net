#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""CI watchdog: no job may wait for a runner unnoticed (ci-watchdog.yml, docs/guides/test-environments.md).

Finds jobs queued or pending longer than --stall minutes, says why (missing label, concurrency
group held by a stuck run, runner offline), keeps one open issue labelled ci-watchdog as the
alarm (comments only when the set of stuck jobs changes, closes it when the queue is clear) and,
with --auto-cancel, cancels stuck Lab bench runs that can never start or are superseded.
Standard library only. Usage: GITHUB_TOKEN=... GITHUB_REPOSITORY=owner/repo ci_watchdog.py [--dry-run]
       ci_watchdog.py --lint [workflow files]   fail if a job targets a lab runner with a label it lacks
"""

from __future__ import annotations

import argparse
import contextlib
import datetime as dt
import json
import os
import re
import sys
import urllib.error
import urllib.request

API = os.environ.get("GITHUB_API_URL", "https://api.github.com")
LAB_PREFIX = "mmn-bench"  # lab runners: labels mmn-bench + own name, registered with --no-default-labels
AUTO_CANCEL_WORKFLOWS = {"Lab bench"}  # deploy latest: an older run is worthless once a newer one exists
LABEL = "ci-watchdog"
TITLE = "CI watchdog: jobs waiting for a runner"
MARK = re.compile(r"<!-- ci-watchdog jobs: ([0-9, ]*) -->")


def now() -> dt.datetime:
    return dt.datetime.now(dt.timezone.utc)


def ts(s: str | None) -> dt.datetime | None:
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00")) if s else None


class GitHub:
    def __init__(self, repo: str, token: str, dry: bool):
        self.repo, self.token, self.dry = repo, token, dry

    def call(self, method: str, path: str, body: dict | None = None):
        url = path if path.startswith("http") else f"{API}/repos/{self.repo}{path}"
        if method != "GET" and self.dry:
            print(f"[dry-run] {method} {url} {json.dumps(body) if body else ''}")
            return {}
        req = urllib.request.Request(url, method=method, data=json.dumps(body).encode() if body else None)
        req.add_header("Authorization", f"Bearer {self.token}")
        req.add_header("Accept", "application/vnd.github+json")
        req.add_header("X-GitHub-Api-Version", "2022-11-28")
        with urllib.request.urlopen(req, timeout=30) as r:  # noqa: S310 (fixed https API URL)
            data = r.read()
        return json.loads(data) if data else {}


def classify(job: dict, run: dict, runners: list[dict] | None) -> str:
    """Why a job has no runner. runners=None when the token cannot list runners."""
    labels = job.get("labels") or []
    if run.get("status") == "pending" or job.get("status") == "pending":
        return "waiting for its concurrency group, held by an older run that does not finish"
    if "self-hosted" in labels and any(lb.startswith(LAB_PREFIX) for lb in labels):
        return "asks for label self-hosted, which the lab runners do not have: it can never start"
    if runners is None:
        return f"no runner picked it up (labels {', '.join(labels)}); runner status not visible to this token"
    fit = [r for r in runners if set(labels) <= {lb["name"] for lb in r.get("labels", [])}]
    if not fit:
        return f"no registered runner has all labels {', '.join(labels)}"
    if not any(r["status"] == "online" for r in fit):
        return "matching runner offline: " + ", ".join(r["name"] for r in fit)
    return "matching runner online but busy or not taking jobs: " + ", ".join(r["name"] for r in fit)


def stuck_jobs(gh: GitHub, stall_min: int, runners: list[dict] | None) -> list[dict]:
    out, limit = [], now() - dt.timedelta(minutes=stall_min)
    for status in ("queued", "pending", "in_progress"):
        for run in gh.call("GET", f"/actions/runs?status={status}&per_page=100").get("workflow_runs", []):
            jobs = gh.call("GET", f"/actions/runs/{run['id']}/jobs?filter=latest&per_page=100").get(
                "jobs", []
            )
            for job in jobs:
                created = ts(job.get("created_at")) or ts(run["created_at"])
                if job["status"] in ("queued", "pending", "waiting") and created and created < limit:
                    age = int((now() - created).total_seconds() // 60)
                    out.append(
                        {
                            "run": run["id"],
                            "job": job["id"],
                            "workflow": run["name"],
                            "name": job["name"],
                            "age": age,
                            "created": run["created_at"],
                            "url": job.get("html_url") or run["html_url"],
                            "labels": job.get("labels") or [],
                            "why": classify(job, run, runners),
                        }
                    )
    return out


def lab_runners(gh: GitHub) -> list[dict] | None:
    tok = os.environ.get("RUNNERS_TOKEN")  # optional fine-grained token with Administration: read
    try:
        return GitHub(gh.repo, tok or gh.token, True).call("GET", "/actions/runners?per_page=100")["runners"]
    except (urllib.error.HTTPError, KeyError):
        return None  # GITHUB_TOKEN cannot list self-hosted runners


def to_cancel(stuck: list[dict], gh: GitHub) -> set[int]:
    """Stuck runs of AUTO_CANCEL_WORKFLOWS that can never start or have a newer run of the same workflow."""
    runs: set[int] = set()
    for s in stuck:
        if s["workflow"] not in AUTO_CANCEL_WORKFLOWS:
            continue
        if "can never start" in s["why"]:
            runs.add(s["run"])
            continue
        newer = gh.call("GET", "/actions/runs?per_page=20").get("workflow_runs", [])
        if any(r["name"] == s["workflow"] and r["created_at"] > s["created"] for r in newer):
            runs.add(s["run"])
    return runs


def owners() -> list[str]:
    with contextlib.suppress(OSError), open(".github/CODEOWNERS", encoding="utf-8") as f:
        for line in f:
            if line.split() and line.split()[0] == "*":
                return [o.lstrip("@") for o in line.split()[1:] if o.startswith("@") and "/" not in o]
    return []


def report(stuck: list[dict], runners: list[dict] | None, cancelled: set[int]) -> str:
    lines = [f"Jobs waiting for a runner longer than the limit ({now():%Y-%m-%d %H:%M} UTC):", ""]
    lines += ["| workflow | job | waiting | why |", "|---|---|---|---|"]
    for s in stuck:
        c = " (cancelled by the watchdog)" if s["run"] in cancelled else ""
        lines.append(f"| {s['workflow']} | [{s['name']}]({s['url']}) | {s['age']} min | {s['why']}{c} |")
    if runners is not None:
        lab = [r for r in runners if r["name"].startswith(LAB_PREFIX)]
        lines += ["", "Lab runners: " + ", ".join(f"{r['name']} {r['status']}" for r in lab)]
    lines += ["", "What to do: docs/guides/test-environments.md, section *Runner watchdog*."]
    lines.append(f"<!-- ci-watchdog jobs: {', '.join(str(s['job']) for s in stuck)} -->")
    return "\n".join(lines)


def alarm(gh: GitHub, stuck: list[dict], body: str) -> None:
    issues = gh.call("GET", f"/issues?state=open&labels={LABEL}&per_page=10")
    issue = issues[0] if isinstance(issues, list) and issues else None
    if not stuck:
        if issue:
            gh.call("POST", f"/issues/{issue['number']}/comments", {"body": "Queue clear, closing."})
            gh.call("PATCH", f"/issues/{issue['number']}", {"state": "closed"})
        return
    if not issue:
        with contextlib.suppress(urllib.error.HTTPError):  # label exists
            gh.call("POST", "/labels", {"name": LABEL, "color": "b60205", "description": "CI watchdog alarm"})
        gh.call("POST", "/issues", {"title": TITLE, "body": body, "labels": [LABEL], "assignees": owners()})
        return
    old = MARK.search(issue.get("body") or "")
    gh.call("PATCH", f"/issues/{issue['number']}", {"body": body})
    if not old or old.group(1) != MARK.search(body).group(1):  # new or changed stuck jobs: notify again
        gh.call("POST", f"/issues/{issue['number']}/comments", {"body": body})


def lint(files: list[str]) -> int:
    """runs-on naming a lab runner must not ask for self-hosted (the runners have no default labels)."""
    bad = 0
    for f in files:
        with open(f, encoding="utf-8") as fh:
            lines = fh.readlines()
        for n, line in enumerate(lines, 1):
            code = line.split("#", 1)[0]
            if "runs-on" in code and "self-hosted" in code and ("matrix.host" in code or LAB_PREFIX in code):
                print(f"{f}:{n}: lab runners have no self-hosted label; use runs-on: <runner label> only")
                bad += 1
    return 1 if bad else 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--stall", type=int, default=int(os.environ.get("STALL_MINUTES", "30")))
    ap.add_argument("--auto-cancel", action="store_true", default=os.environ.get("AUTO_CANCEL") == "true")
    ap.add_argument("--dry-run", action="store_true", help="read only: print writes instead of doing them")
    ap.add_argument("--lint", nargs="*", metavar="WORKFLOW", help="check workflow files and exit")
    a = ap.parse_args()
    if a.lint is not None:
        import glob

        return lint(a.lint or sorted(glob.glob(".github/workflows/*.yml")))
    gh = GitHub(os.environ["GITHUB_REPOSITORY"], os.environ["GITHUB_TOKEN"], a.dry_run)
    runners = lab_runners(gh)
    stuck = stuck_jobs(gh, a.stall, runners)
    cancelled = to_cancel(stuck, gh) if a.auto_cancel else set()
    for r in sorted(cancelled):
        gh.call("POST", f"/actions/runs/{r}/cancel")
    body = report(stuck, runners, cancelled)
    print(body if stuck else "OK: no job waits for a runner")
    if os.environ.get("GITHUB_STEP_SUMMARY"):
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as f:
            f.write((body if stuck else "OK: no job waits for a runner") + "\n")
    alarm(gh, stuck, body)
    return 1 if stuck and not cancelled >= {s["run"] for s in stuck} else 0


if __name__ == "__main__":
    sys.exit(main())
