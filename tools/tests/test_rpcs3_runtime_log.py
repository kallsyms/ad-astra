"""Explicit isolated profile logs must not select another client's cache."""

import argparse
import os
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_memory
import rpcs3ctl


class RuntimeLogTests(unittest.TestCase):
    def test_explicit_profile_log_overrides_legacy_cache(self):
        with patch.dict(os.environ, {
            "RPCS3_RUNTIME_LOG": "/run/.config/rpcs3/RPCS3.log",
            "XDG_CACHE_HOME": "/another-client/cache",
        }):
            self.assertEqual(
                rpcs3ctl.rpcs3_runtime_log_path(),
                Path("/run/.config/rpcs3/RPCS3.log"),
            )

    def test_unconfigured_linux_profile_retains_existing_cache_rule(self):
        with patch.dict(os.environ, {"XDG_CACHE_HOME": "/trial/cache"}, clear=True), \
             patch.object(rpcs3ctl.sys, "platform", "linux"):
            self.assertEqual(
                rpcs3ctl.rpcs3_runtime_log_path(),
                Path("/trial/cache/rpcs3/RPCS3.log"),
            )

    def test_snapshot_default_and_explicit_argument_use_selected_log(self):
        with patch.dict(os.environ, {
            "RPCS3_RUNTIME_LOG": "/run/.config/rpcs3/RPCS3.log",
        }):
            parser = argparse.ArgumentParser()
            rpcs3_memory.configure(parser.add_subparsers(dest="command"))
            args = parser.parse_args(["memory", "snapshot", "--output-dir", "trial"])
            self.assertEqual(args.rpcs3_log, "/run/.config/rpcs3/RPCS3.log")
            args = parser.parse_args([
                "memory", "snapshot", "--output-dir", "trial",
                "--rpcs3-log", "/explicit/log",
            ])
            self.assertEqual(args.rpcs3_log, "/explicit/log")
