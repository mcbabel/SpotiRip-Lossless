#!/usr/bin/env python3
"""Exercise the packaged terminal UI and its version worker offline on Linux."""

import errno
import fcntl
import os
from pathlib import Path
import pty
import re
import select
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import time

# tcell redraws only changed cells. Check output from each step separately.
CSI = re.compile(rb"\x1b\[[0-?]*[ -/]*[@-~]")


def expect(fd, *words):
    output = bytearray()
    deadline = time.monotonic() + 10
    while (remaining := deadline - time.monotonic()) > 0:
        if not select.select([fd], [], [], remaining)[0]:
            break
        try:
            block = os.read(fd, 65536)
        except OSError as exc:
            if exc.errno != errno.EIO:
                raise
            break
        if not block:
            break
        output.extend(block)
        plain = CSI.sub(b"", output)
        if all(word in plain for word in words):
            return
    raise RuntimeError(f"Missing terminal output {words!r}")


def check_preferences(exe):
    def run(*args):
        return subprocess.check_output([exe, *args], text=True, timeout=10)

    run("--save-profile", "Phone", "--folders", "none", "--file-name", "title",
        "--audio-quality", "ogg320")
    if "downloads/Low Tide.ogg" not in run("--profile", "Phone", "--preview"):
        raise RuntimeError("Unexpected profile preview")
    if "downloads/Low Tide.m4a" not in run("--audio-quality", "aac", "--profile", "Phone", "--preview"):
        raise RuntimeError("Explicit quality override was lost")
    episode = "spotify:episode:0123456789abcdefghijkL"
    unavailable = run("--preview", "--audio-quality", "flac", episode)
    if "podcasts do not offer FLAC" not in unavailable or ".flac" in unavailable:
        raise RuntimeError("Unsupported podcast preview")
    if ".ogg" not in run("--preview", episode):
        raise RuntimeError("Unexpected podcast extension")
    run("--save-profile", "default", "--compact", "--reduce-motion")
    run("--reset-settings")
    if run("--list-profiles").splitlines() != ["Phone"]:
        raise RuntimeError("Reset affected other profiles")
    print("Offline profile and availability checks passed")


def main(binary):
    exe = str(Path(binary).resolve())
    os.environ.pop("SPOTIRIP_TUI_EVENTS", None)
    os.environ.pop("SPOTIFY_CREDENTIALS", None)
    check_preferences(exe)
    version = subprocess.check_output([exe, "--version"], timeout=10).strip()
    if not re.fullmatch(rb"\d+(?:\.\d+)+", version):
        raise RuntimeError("Unexpected CLI version")
    pid, fd = pty.fork()
    if pid == 0:
        os.environ["TERM"] = "xterm-256color"
        fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", 31, 112, 0, 0))
        os.execl(exe, exe)
    try:
        expect(fd, b"Ready", b"Paste a Spotify link")
        os.write(fd, b"4")
        expect(fd, b"Check version", b"Reduce motion")
        # From the last System row, move up twice and review the selection.
        os.write(fd, b"\x1bOF\x1bOA\x1bOA\r")
        expect(fd, b"Review  /  Check version")
        os.write(fd, b"\r")
        expect(fd, b"Completed", version)
        os.write(fd, b"q")
        deadline = time.monotonic() + 5
        while time.monotonic() < deadline:
            done, status = os.waitpid(pid, os.WNOHANG)
            if done:
                pid = None
                if status:
                    raise RuntimeError(f"Terminal exited with status {status}")
                print(f"Terminal version check passed ({version.decode()})")
                return
            time.sleep(0.05)
        raise RuntimeError("Terminal did not exit")
    finally:
        if pid:
            os.kill(pid, signal.SIGKILL)
            os.waitpid(pid, 0)
        os.close(fd)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as config:
        os.environ["XDG_CONFIG_HOME"] = config
        main(sys.argv[1])
