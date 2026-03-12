#!/usr/bin/env python3
"""Virtual RTSP camera simulator.

Serves a video file (or generated test pattern) as an RTSP stream using ffmpeg.
Environment variables:
  VIDEO_PATH — Path to video file (default: /video/sample.mp4)
  RTSP_PORT  — RTSP server port (default: 8554)
"""

import os
import subprocess
import sys
import time

VIDEO = os.environ.get("VIDEO_PATH", "/video/sample.mp4")
PORT = int(os.environ.get("RTSP_PORT", "8554"))


def generate_test_pattern():
    """Generate a test pattern video if no sample video exists."""
    test_video = "/tmp/test_pattern.mp4"
    print("Generating test pattern video...", file=sys.stderr)
    subprocess.run([
        "ffmpeg", "-y",
        "-f", "lavfi",
        "-i", "testsrc=duration=60:size=640x480:rate=15",
        "-c:v", "libx264",
        "-preset", "ultrafast",
        test_video,
    ], check=True, capture_output=True)
    return test_video


def main():
    video_path = VIDEO
    if not os.path.exists(video_path):
        print(f"Video file {video_path} not found, generating test pattern", file=sys.stderr)
        try:
            video_path = generate_test_pattern()
        except (subprocess.CalledProcessError, FileNotFoundError):
            print("ffmpeg not available, exiting", file=sys.stderr)
            # Keep container running for health checks
            while True:
                time.sleep(60)

    print(f"Starting RTSP stream on port {PORT} from {video_path}", file=sys.stderr)

    while True:
        proc = subprocess.Popen([
            "ffmpeg",
            "-re",
            "-stream_loop", "-1",
            "-i", video_path,
            "-c:v", "libx264",
            "-preset", "ultrafast",
            "-tune", "zerolatency",
            "-f", "rtsp",
            f"rtsp://0.0.0.0:{PORT}/stream",
        ])
        proc.wait()
        print("RTSP stream process exited, restarting in 2s...", file=sys.stderr)
        time.sleep(2)


if __name__ == "__main__":
    main()
