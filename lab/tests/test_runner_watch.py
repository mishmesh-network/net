# SPDX-License-Identifier: GPL-3.0-or-later
"""Decision rules of mmlab.runner_watch (no network)."""

from datetime import datetime, timezone

from mmlab.runner_watch import Finding, body, keys_of, offline, starved, stuck_jobs

NOW = datetime(2026, 12, 10, 19, 0, tzinfo=timezone.utc)


def job(
    status="queued", conclusion=None, runner=None, created="2026-12-10T18:00:00Z", labels=("mmn-bench-240",)
):
    return {
        "name": "deploy",
        "html_url": "https://example/job",
        "status": status,
        "conclusion": conclusion,
        "runner_name": runner,
        "created_at": created,
        "labels": list(labels),
    }


def test_job_waiting_longer_than_limit_is_stuck() -> None:
    assert [f.key for f in stuck_jobs([job()], NOW, 30)] == ["stuck:mmn-bench-240"]


def test_fresh_or_running_jobs_are_not_stuck() -> None:
    fresh = job(created="2026-12-10T18:45:00Z")
    running = job(status="in_progress", runner="mmn-bench-240")
    assert stuck_jobs([fresh, running], NOW, 30) == []


def test_pending_job_counts_too() -> None:
    assert stuck_jobs([job(status="pending")], NOW, 30)


def cancelled_run(when: str):
    return (
        {"status": "completed", "conclusion": "cancelled", "created_at": when},
        [job(status="completed", conclusion="cancelled")],
    )


def test_runs_cancelled_before_reaching_a_runner_are_starved() -> None:
    runs = [cancelled_run("2026-12-10T18:50:00Z"), cancelled_run("2026-12-10T18:46:00Z")]
    found = starved("lab-bench.yml", runs, 2)
    assert [f.key for f in found] == ["starved:lab-bench.yml"]
    assert "since 2026-12-10T18:46:00Z" in found[0].text


def test_a_run_that_got_a_runner_resets_the_count() -> None:
    ok = (
        {"status": "completed", "conclusion": "success", "created_at": "x"},
        [job(status="completed", conclusion="success", runner="mmn-bench-240")],
    )
    assert starved("lab-bench.yml", [cancelled_run("a"), ok, cancelled_run("b")], 2) == []


def test_skipped_and_running_runs_are_ignored() -> None:
    skipped = ({"status": "completed", "conclusion": "skipped"}, [job(conclusion="skipped")])
    pending = ({"status": "pending", "conclusion": None}, [job(status="pending")])
    runs = [pending, cancelled_run("a"), skipped, cancelled_run("b")]
    assert starved("lab-bench.yml", runs, 2)


def test_offline_runner_per_label() -> None:
    runners = [
        {"name": "mmn-bench-240", "status": "offline", "labels": [{"name": "mmn-bench-240"}]},
        {"name": "mmn-bench-241", "status": "online", "labels": [{"name": "mmn-bench-241"}]},
    ]
    found = offline(runners, ["mmn-bench-240", "mmn-bench-241", "mmn-bench-242"])
    assert [f.key for f in found] == ["offline:mmn-bench-240", "offline:mmn-bench-242"]
    assert "mmn-bench-240 (offline)" in found[0].text
    assert "none registered" in found[1].text


def test_issue_body_round_trips_the_keys() -> None:
    text = body([Finding("a:1", "one"), Finding("b:2", "two")], NOW)
    assert keys_of(text) == {"a:1", "b:2"}
