#!/usr/bin/env python3
"""Generate small GDB command files for RPCS3/Destiny runtime probes."""

from __future__ import annotations

import argparse
from pathlib import Path
import shlex
import subprocess
import sys


REPO_ROOT = Path(__file__).resolve().parents[1]
DEFAULT_OUT_DIR = REPO_ROOT / ".d1" / "gdb"
DEFAULT_OUTPUTS = {
    "event-replay": DEFAULT_OUT_DIR / "event-replay.gdb",
    "response-dispatch": DEFAULT_OUT_DIR / "response-dispatch.gdb",
}


def event_replay_commands(host: str, port: int, break_kind: str, continue_after_hit: bool) -> str:
    post_hit = "continue" if continue_after_hit else 'printf "[d1] target is stopped; run continue when done inspecting\\n"'
    return f"""set pagination off
set confirm off
set breakpoint pending on
handle SIGTRAP nostop noprint pass
set architecture powerpc:common64
set endian big
target remote {host}:{port}
{break_kind} *0x00419dcc
commands
  silent
  printf "\\n[d1] hit 0x00419dcc event replay\\n"
  printf "[d1] r3(event)=0x%08lx lr=0x%08lx nia=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$lr, (unsigned long)$pc
  set $evt = (unsigned int)$r3
  set $game_base = *(unsigned int*)0x0197ede0
  set $sim_ptr = *(unsigned int*)0x0197ede4
  set $mgr_base = *(unsigned int*)0x019068a0
  printf "[d1] DAT_0197ede0=0x%08x DAT_0197ede4=0x%08x DAT_019068a0=0x%08x\\n", $game_base, $sim_ptr, $mgr_base
  if $game_base != 0
    printf "[d1] game bytes +0/+1/+0x2740: 0x%02x 0x%02x 0x%02x\\n", *(unsigned char*)$game_base, *(unsigned char*)($game_base+1), *(unsigned char*)($game_base+0x2740)
  end
  if $sim_ptr != 0
    printf "[d1] *DAT_0197ede4=0x%08x\\n", *(unsigned int*)$sim_ptr
  end
  if $evt != 0
    printf "[d1] event first words:\\n"
    x/16wx $evt
    printf "[d1] event context spans around +0xec and +0x200f0:\\n"
    x/8wx $evt+0xec
    x/8wx $evt+0x200f0
    set $event_index = *(unsigned int*)($evt+4)
    set $table_index = *(unsigned int*)($evt+8)
    printf "[d1] event[1]=0x%08x (%u)\\n", $event_index, $event_index
    printf "[d1] event[2]=0x%08x (%u)\\n", $table_index, $table_index
    if $mgr_base != 0
      set $mgr = $mgr_base + $event_index * 16840
      printf "[d1] manager=0x%08x manager+0x8c=0x%08x\\n", $mgr, *(unsigned int*)($mgr+0x8c)
      printf "[d1] manager+0x41c4=0x%08x manager+4=0x%08x\\n", *(unsigned int*)($mgr+0x41c4), $mgr+4
      printf "[d1] manager queue counters +0x118/+0x11c/+0x120/+0x2124/+0x21b8:\\n"
      x/wx $mgr+0x118
      x/wx $mgr+0x11c
      x/wx $mgr+0x120
      x/wx $mgr+0x2124
      x/wx $mgr+0x21b8
    end
  end
  bt 6
  {post_hit}
end
{break_kind} *0x00419dfc
commands
  silent
  printf "\\n[d1] branch 0x00419dfc: both gates true, route to 0x00418530\\n"
  printf "[d1] r3=0x%08lx lr=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$lr
  {post_hit}
end
{break_kind} *0x00419e20
commands
  silent
  printf "\\n[d1] branch 0x00419e20: fallback manager route to 0x0041849c\\n"
  printf "[d1] r3(manager)=0x%08lx r4(event)=0x%08lx lr=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$r4, (unsigned long)$lr
  if (unsigned int)$r3 != 0
    printf "[d1] manager+0x8c=0x%08x manager+0x41c4=0x%08x\\n", *(unsigned int*)($r3+0x8c), *(unsigned int*)($r3+0x41c4)
  end
  {post_hit}
end
printf "[d1] event-replay breakpoints installed; continuing target\\n"
continue
"""


def response_dispatch_commands(host: str, port: int, break_kind: str, continue_after_hit: bool) -> str:
    post_hit = "continue" if continue_after_hit else 'printf "[d1] target is stopped; run continue when done inspecting\\n"'
    return f"""set pagination off
set confirm off
set breakpoint pending on
handle SIGTRAP nostop noprint pass
set architecture powerpc:common64
set endian big
target remote {host}:{port}
{break_kind} *0x008248b0
commands
  silent
  printf "\\n[d1] hit 0x008248b0 type-17 serializer/local dispatch about to call 0x00419d90\\n"
  printf "[d1] r30(object)=0x%08lx lr=0x%08lx nia=0x%08lx\\n", (unsigned long)$r30, (unsigned long)$lr, (unsigned long)$pc
  set $obj = (unsigned int)$r30
  if $obj != 0
    printf "[d1] object header and first payload bytes:\\n"
    x/16wx $obj
    x/32bx $obj+0x10
    printf "[d1] object[0]=0x%08x object[1]=0x%08x object[2]=0x%08x object[3]=0x%08x\\n", *(unsigned int*)$obj, *(unsigned int*)($obj+4), *(unsigned int*)($obj+8), *(unsigned int*)($obj+0xc)
  end
  {post_hit}
end
{break_kind} *0x00419d90
commands
  silent
  printf "\\n[d1] hit 0x00419d90 local generated-response dispatch\\n"
  printf "[d1] r3(object)=0x%08lx lr=0x%08lx nia=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$lr, (unsigned long)$pc
  set $obj = (unsigned int)$r3
  set $mgr_base = *(unsigned int*)0x019068a0
  if $obj != 0
    set $event_index = *(unsigned int*)($obj+4)
    printf "[d1] object[0]=0x%08x object[1]=0x%08x object[2]=0x%08x object[3]=0x%08x\\n", *(unsigned int*)$obj, $event_index, *(unsigned int*)($obj+8), *(unsigned int*)($obj+0xc)
    x/16wx $obj
    x/32bx $obj+0x10
    if $mgr_base != 0
      set $mgr = $mgr_base + $event_index * 16840
      printf "[d1] derived manager=0x%08x manager+0x8c=0x%08x queue +0x118/+0x11c/+0x120/+0x2124/+0x21b8:\\n", $mgr, *(unsigned int*)($mgr+0x8c)
      x/wx $mgr+0x118
      x/wx $mgr+0x11c
      x/wx $mgr+0x120
      x/wx $mgr+0x2124
      x/wx $mgr+0x21b8
    end
  end
  {post_hit}
end
{break_kind} *0x004181cc
commands
  silent
  printf "\\n[d1] hit 0x004181cc generated response parser entry\\n"
  printf "[d1] r3(manager)=0x%08lx r4(object)=0x%08lx lr=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$r4, (unsigned long)$lr
  set $mgr = (unsigned int)$r3
  set $obj = (unsigned int)$r4
  if $mgr != 0
    printf "[d1] manager+0x8c=0x%08x manager+0x41c4=0x%08x manager+4=0x%08x\\n", *(unsigned int*)($mgr+0x8c), *(unsigned int*)($mgr+0x41c4), $mgr+4
    printf "[d1] queue counters +0x118/+0x11c/+0x120/+0x2124/+0x21b8:\\n"
    x/wx $mgr+0x118
    x/wx $mgr+0x11c
    x/wx $mgr+0x120
    x/wx $mgr+0x2124
    x/wx $mgr+0x21b8
  end
  if $obj != 0
    printf "[d1] object header and first payload bytes:\\n"
    x/16wx $obj
    x/32bx $obj+0x10
  end
  bt 6
  {post_hit}
end
{break_kind} *0x00418270
commands
  silent
  printf "\\n[d1] hit 0x00418270 schema parser returned\\n"
  printf "[d1] parse_result(r3)=0x%08lx manager(r29)=0x%08lx object(r30)=0x%08lx decoded_handle_stack=0x%08x\\n", (unsigned long)$r3, (unsigned long)$r29, (unsigned long)$r30, *(unsigned int*)($r1+0x70)
  if (unsigned int)$r30 != 0
    printf "[d1] object[0]=0x%08x object[2]=0x%08x object[3]=0x%08x\\n", *(unsigned int*)$r30, *(unsigned int*)($r30+8), *(unsigned int*)($r30+0xc)
  end
  {post_hit}
end
{break_kind} *0x004182b4
commands
  silent
  printf "\\n[d1] hit 0x004182b4 about to queue parsed generated response\\n"
  printf "[d1] args r3=0x%08lx r4=0x%08lx r5=0x%08lx r6=0x%08lx r7=0x%08lx r8=0x%08lx r9=0x%08lx r10=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$r4, (unsigned long)$r5, (unsigned long)$r6, (unsigned long)$r7, (unsigned long)$r8, (unsigned long)$r9, (unsigned long)$r10
  {post_hit}
end
{break_kind} *0x00417740
commands
  silent
  printf "\\n[d1] hit 0x00417740 queue insert\\n"
  printf "[d1] args r3(manager)=0x%08lx r4=0x%08lx r5=0x%08lx r6=0x%08lx r7=0x%08lx r8=0x%08lx r9=0x%08lx r10=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$r4, (unsigned long)$r5, (unsigned long)$r6, (unsigned long)$r7, (unsigned long)$r8, (unsigned long)$r9, (unsigned long)$r10
  if (unsigned int)$r3 != 0
    printf "[d1] queue counters before insert +0x118/+0x11c/+0x120/+0x2124/+0x21b8:\\n"
    x/wx $r3+0x118
    x/wx $r3+0x11c
    x/wx $r3+0x120
    x/wx $r3+0x2124
    x/wx $r3+0x21b8
  end
  {post_hit}
end
{break_kind} *0x0041865c
commands
  silent
  printf "\\n[d1] hit 0x0041865c primary queue drain/serialize\\n"
  printf "[d1] r3=0x%08lx r4=0x%08lx r5=0x%08lx r6=0x%08lx r7=0x%08lx lr=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$r4, (unsigned long)$r5, (unsigned long)$r6, (unsigned long)$r7, (unsigned long)$lr
  {post_hit}
end
{break_kind} *0x004182c8
commands
  silent
  printf "\\n[d1] hit 0x004182c8 generated completion consumer\\n"
  printf "[d1] args r3=0x%08lx r4=0x%08lx r5=0x%08lx r6=0x%08lx r7=0x%08lx r8=0x%08lx r9=0x%08lx r10=0x%08lx lr=0x%08lx\\n", (unsigned long)$r3, (unsigned long)$r4, (unsigned long)$r5, (unsigned long)$r6, (unsigned long)$r7, (unsigned long)$r8, (unsigned long)$r9, (unsigned long)$r10, (unsigned long)$lr
  bt 6
  {post_hit}
end
printf "[d1] response-dispatch breakpoints installed; continuing target\\n"
continue
"""


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "probe",
        choices=tuple(DEFAULT_OUTPUTS),
        help="Probe command file to generate.",
    )
    parser.add_argument("--host", default="127.0.0.1", help="RPCS3 GDB stub host.")
    parser.add_argument("--port", type=int, default=2345, help="RPCS3 GDB stub port.")
    parser.add_argument(
        "--break-kind",
        choices=("break", "hbreak"),
        default="break",
        help="Breakpoint command to use. hbreak is available for experiments, but RPCS3's stub may reject it.",
    )
    parser.add_argument(
        "--continue-after-hit",
        action="store_true",
        help="Automatically continue after printing the probe values. By default the target remains stopped at the hit.",
    )
    parser.add_argument(
        "--output",
        type=Path,
        default=None,
        help="Path for the generated GDB command file.",
    )
    parser.add_argument(
        "--run",
        action="store_true",
        help="Run gdb -q -x against the generated file after writing it.",
    )
    parser.add_argument("--gdb", default="gdb", help="GDB executable.")
    return parser


def main(argv: list[str]) -> int:
    args = build_parser().parse_args(argv)
    if args.probe == "event-replay":
        commands = event_replay_commands(args.host, args.port, args.break_kind, args.continue_after_hit)
    elif args.probe == "response-dispatch":
        commands = response_dispatch_commands(args.host, args.port, args.break_kind, args.continue_after_hit)
    else:
        raise AssertionError(args.probe)

    output = args.output or DEFAULT_OUTPUTS[args.probe]
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(commands, encoding="utf-8")
    print(f"wrote {output}")
    print(f"run with: {shlex.join([args.gdb, '-q', '-x', str(output)])}")

    if not args.run:
        return 0
    return subprocess.call([args.gdb, "-q", "-x", str(output)])


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
