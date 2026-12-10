# SPDX-License-Identifier: GPL-3.0-or-later
"""CI watchdog (.github/scripts/ci_watchdog.py): why a job has no runner, and the workflow lint."""

from __future__ import annotations

import importlib.util
from pathlib import Path

SRC = Path(__file__).resolve().parents[2] / ".github/scripts/ci_watchdog.py"
spec = importlib.util.spec_from_file_location("ci_watchdog", SRC)
wd = importlib.util.module_from_spec(spec)
spec.loader.exec_module(wd)

RUNNERS = [
    {
        "name": "mmn-bench-241",
        "status": "online",
        "labels": [{"name": "mmn-bench"}, {"name": "mmn-bench-241"}],
    },
    {
        "name": "mmn-bench-240",
        "status": "offline",
        "labels": [{"name": "mmn-bench"}, {"name": "mmn-bench-240"}],
    },
]


def job(labels, status="queued"):
    return {"labels": labels, "status": status}


def test_self_hosted_on_lab_runner_never_starts():  # the 2026-12-10 case: run 48519852559
    why = wd.classify(job(["self-hosted", "mmn-bench-240"]), {"status": "queued"}, None)
    assert "can never start" in why


def test_pending_means_concurrency_group():
    assert "concurrency group" in wd.classify(
        job(["mmn-bench-241"], "pending"), {"status": "pending"}, RUNNERS
    )


def test_offline_runner():
    assert "offline: mmn-bench-240" in wd.classify(job(["mmn-bench-240"]), {"status": "queued"}, RUNNERS)


def test_missing_label_and_online_busy():
    assert "no registered runner" in wd.classify(job(["mmn-bench-999"]), {"status": "queued"}, RUNNERS)
    assert "online but busy" in wd.classify(job(["mmn-bench-241"]), {"status": "queued"}, RUNNERS)


def test_runner_list_hidden_from_token():
    assert "not visible" in wd.classify(job(["ubuntu-latest"]), {"status": "queued"}, None)


def test_lint(tmp_path):
    bad = tmp_path / "bad.yml"
    bad.write_text('    runs-on: [self-hosted, "${{ matrix.host }}"]\n')
    good = tmp_path / "good.yml"
    good.write_text("    runs-on: ${{ matrix.host }}  # the lab runners have no default self-hosted label\n")
    assert wd.lint([str(bad)]) == 1
    assert wd.lint([str(good)]) == 0
