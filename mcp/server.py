"""
bcron MCP server — wraps the bcron CLI scheduler for use as an MCP tool.

Strategy:
  - Write operations (schedule, daemon control): shell out to bcron binary
  - Read operations (list, get, logs): query SQLite directly for speed
  - cancel_task: direct DB UPDATE (no bcron cancel CLI command exists)
"""

from __future__ import annotations

import os
import sqlite3
import subprocess
from datetime import datetime, timezone
from typing import Optional

from mcp.server.fastmcp import FastMCP

# ── Constants ────────────────────────────────────────────────────────────────

BCRON_BIN = "/Users/mitchel/Dev/bash-cron/bin/bcron"
DB_PATH = os.path.expanduser("~/.config/bcron/bcron.db")

TASK_STATUSES = {"pending", "running", "completed", "failed", "cancelled"}

# ── FastMCP server ────────────────────────────────────────────────────────────

mcp = FastMCP(
    name="bcron",
    instructions=(
        "Tools for managing bcron scheduled tasks. "
        "Use schedule_task to add new tasks, list_tasks to see all tasks, "
        "get_task to inspect a specific task, get_task_logs to see output, "
        "cancel_task to cancel a pending task, and daemon_status/daemon_start "
        "to manage the background scheduler daemon."
    ),
)

# ── Helpers ───────────────────────────────────────────────────────────────────

def run_bcron(*args: str, timeout: int = 30) -> str:
    """Run bcron binary; raise RuntimeError on non-zero exit."""
    result = subprocess.run(
        [BCRON_BIN, *args],
        capture_output=True,
        text=True,
        timeout=timeout,
    )
    if result.returncode != 0:
        msg = result.stderr.strip() or result.stdout.strip()
        raise RuntimeError(f"bcron {args[0]} failed (exit {result.returncode}): {msg}")
    return result.stdout.strip()


def get_db(read_only: bool = True) -> sqlite3.Connection:
    mode = "ro" if read_only else "rwc"
    conn = sqlite3.connect(f"file:{DB_PATH}?mode={mode}", uri=True)
    conn.row_factory = sqlite3.Row
    return conn


def task_row(row: sqlite3.Row) -> dict:
    return {
        "id": row["id"],
        "name": row["name"],
        "command": row["command"],
        "scheduled_time": row["scheduled_time"],
        "timezone": row["timezone"],
        "status": row["status"],
        "created_at": row["created_at"],
        "updated_at": row["updated_at"],
    }


def exec_row(row: sqlite3.Row) -> dict:
    return {
        "id": row["id"],
        "task_id": row["task_id"],
        "started_at": row["started_at"],
        "completed_at": row["completed_at"],
        "exit_code": row["exit_code"],
        "stdout": row["stdout"],
        "stderr": row["stderr"],
        "status": row["status"],
    }


# ── Tools ─────────────────────────────────────────────────────────────────────

@mcp.tool()
def schedule_task(name: str, command: str, at: str, timezone: str = "UTC") -> str:
    """
    Schedule a command to run at a specific time.

    Args:
        name:     Unique name for the task (e.g. "magicsync-check").
        command:  Shell command to run (e.g. "magicsync status --source-ip 1.2.3.4").
        at:       Scheduled time. Accepts "2026-03-01 14:00 UTC", "2026-03-01T14:00:00Z",
                  or "2026-03-01 09:00 EST".
        timezone: IANA timezone (default "UTC"). Used when `at` has no timezone info.

    Returns:
        Confirmation string with the assigned task ID.
    """
    return run_bcron("add", command, "--at", at, "--name", name, "--timezone", timezone)


@mcp.tool()
def list_tasks(status: Optional[str] = None) -> list[dict]:
    """
    List all scheduled tasks.

    Args:
        status: Optional filter — one of: pending, running, completed, failed, cancelled.
                If omitted, returns all tasks.

    Returns:
        List of task objects.
    """
    if status is not None and status not in TASK_STATUSES:
        raise ValueError(f"Invalid status '{status}'. Must be one of: {', '.join(sorted(TASK_STATUSES))}")

    with get_db() as conn:
        if status:
            rows = conn.execute(
                "SELECT * FROM tasks WHERE status = ? ORDER BY created_at DESC",
                (status,),
            ).fetchall()
        else:
            rows = conn.execute(
                "SELECT * FROM tasks ORDER BY created_at DESC"
            ).fetchall()
    return [task_row(r) for r in rows]


@mcp.tool()
def get_task(id: Optional[int] = None, name: Optional[str] = None) -> dict:
    """
    Get a single task by numeric ID or by name.

    Args:
        id:   Task ID (takes precedence over name if both given).
        name: Task name (exact match).

    Returns:
        Task object.
    """
    if id is None and name is None:
        raise ValueError("Must provide either 'id' or 'name'")

    with get_db() as conn:
        if id is not None:
            row = conn.execute("SELECT * FROM tasks WHERE id = ?", (id,)).fetchone()
        else:
            row = conn.execute("SELECT * FROM tasks WHERE name = ?", (name,)).fetchone()

    if row is None:
        identifier = f"id={id}" if id is not None else f"name='{name}'"
        raise ValueError(f"Task not found: {identifier}")
    return task_row(row)


@mcp.tool()
def get_task_logs(task_id: Optional[int] = None, task_name: Optional[str] = None) -> dict:
    """
    Get stdout/stderr from the most recent execution of a task.

    Args:
        task_id:   Numeric task ID (takes precedence over task_name if both given).
        task_name: Task name.

    Returns:
        Dict with task_name, status, exit_code, stdout, stderr, started_at, completed_at.
        stdout/stderr are None if the task has never been executed.
    """
    if task_id is None and task_name is None:
        raise ValueError("Must provide either 'task_id' or 'task_name'")

    with get_db() as conn:
        # Resolve name → id
        if task_id is None:
            row = conn.execute("SELECT id, name FROM tasks WHERE name = ?", (task_name,)).fetchone()
            if row is None:
                raise ValueError(f"Task not found: name='{task_name}'")
            task_id = row["id"]
            resolved_name = row["name"]
        else:
            row = conn.execute("SELECT name FROM tasks WHERE id = ?", (task_id,)).fetchone()
            if row is None:
                raise ValueError(f"Task not found: id={task_id}")
            resolved_name = row["name"]

        exec_row_result = conn.execute(
            "SELECT * FROM executions WHERE task_id = ? ORDER BY started_at DESC LIMIT 1",
            (task_id,),
        ).fetchone()

    if exec_row_result is None:
        return {
            "task_id": task_id,
            "task_name": resolved_name,
            "message": "No executions found for this task",
            "stdout": None,
            "stderr": None,
        }

    result = exec_row(exec_row_result)
    result["task_name"] = resolved_name
    return result


@mcp.tool()
def cancel_task(task_id: Optional[int] = None, task_name: Optional[str] = None) -> dict:
    """
    Cancel a pending task so it does not execute.

    Only tasks with status 'pending' can be cancelled.

    Args:
        task_id:   Numeric task ID (takes precedence over task_name if both given).
        task_name: Task name.

    Returns:
        Updated task confirming cancellation.
    """
    if task_id is None and task_name is None:
        raise ValueError("Must provide either 'task_id' or 'task_name'")

    conn = get_db(read_only=False)
    try:
        if task_id is None:
            row = conn.execute("SELECT id, name, status FROM tasks WHERE name = ?", (task_name,)).fetchone()
            if row is None:
                raise ValueError(f"Task not found: name='{task_name}'")
        else:
            row = conn.execute("SELECT id, name, status FROM tasks WHERE id = ?", (task_id,)).fetchone()
            if row is None:
                raise ValueError(f"Task not found: id={task_id}")

        if row["status"] != "pending":
            raise ValueError(
                f"Cannot cancel task '{row['name']}' (id={row['id']}): "
                f"status is '{row['status']}', only 'pending' tasks can be cancelled."
            )

        now = datetime.now(timezone.utc).isoformat()
        conn.execute(
            "UPDATE tasks SET status = 'cancelled', updated_at = ? WHERE id = ?",
            (now, row["id"]),
        )
        conn.commit()
        return {"id": row["id"], "name": row["name"], "status": "cancelled", "updated_at": now}
    finally:
        conn.close()


@mcp.tool()
def daemon_status() -> dict:
    """
    Check whether the bcron scheduler daemon is currently running.

    Returns:
        Dict with: running (bool), pid (int|None), uptime (str|None),
        pending_tasks (int|None), running_tasks (int|None), raw_output (str).
    """
    result = subprocess.run(
        [BCRON_BIN, "daemon", "status"],
        capture_output=True, text=True, timeout=10,
    )
    output = result.stdout.strip()
    running = "Running" in output and "Not Running" not in output

    pid = uptime = pending_tasks = running_tasks = None
    for line in output.splitlines():
        line = line.strip()
        if line.startswith("PID:"):
            try:
                pid = int(line.split(":", 1)[1].strip())
            except ValueError:
                pass
        elif line.startswith("Uptime:"):
            uptime = line.split(":", 1)[1].strip()
        elif line.startswith("Tasks:"):
            parts = line.split(":", 1)[1].strip()
            for seg in parts.split(","):
                tokens = seg.strip().split()
                if len(tokens) == 2:
                    try:
                        count, label = int(tokens[0]), tokens[1]
                        if label == "pending":
                            pending_tasks = count
                        elif label == "running":
                            running_tasks = count
                    except ValueError:
                        pass

    return {
        "running": running,
        "pid": pid,
        "uptime": uptime,
        "pending_tasks": pending_tasks,
        "running_tasks": running_tasks,
        "raw_output": output,
    }


@mcp.tool()
def daemon_start() -> dict:
    """
    Start the bcron scheduler daemon if it is not already running.

    Returns:
        Dict with: started (bool), message (str), pid (int|None).
    """
    status = daemon_status()
    if status["running"]:
        return {
            "started": False,
            "message": f"Daemon already running (PID: {status['pid']})",
            "pid": status["pid"],
        }

    output = run_bcron("daemon", "start", timeout=15)
    new_status = daemon_status()
    return {"started": True, "message": output, "pid": new_status.get("pid")}


# ── Entry point ───────────────────────────────────────────────────────────────

def main():
    mcp.run(transport="stdio")


if __name__ == "__main__":
    main()
