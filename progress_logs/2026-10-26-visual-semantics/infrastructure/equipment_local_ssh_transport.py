#!/usr/bin/python3
"""Execute the standard helper's same-host command without an SSH credential."""

import os
import sys


def main():
    arguments = sys.argv[1:]
    while arguments and arguments[0].startswith("-"):
        option = arguments.pop(0)
        if option == "-o":
            if not arguments:
                raise SystemExit("missing SSH option value")
            arguments.pop(0)
        elif option in {"-T", "-n", "-q"}:
            pass
        else:
            raise SystemExit("unsupported transport option: " + option)
    if len(arguments) != 2 or arguments[0] != "a7950x":
        raise SystemExit("local transport accepts only a7950x and one exact helper command")
    # The normal helpers already construct the complete shell command, quote
    # Docker argv and enforce native ownership/physics/identity guards. This
    # private transport changes only SSH-to-self into the same local shell.
    os.execv("/bin/bash", ["bash", "-lc", arguments[1]])


if __name__ == "__main__":
    main()
