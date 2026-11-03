"""Complete runtime map for the single fresh234 client diagnostic."""
import os
from runtime019 import ROOT, BUNDLE, TOOLS, VALUES as ORIGINAL_VALUES

VALUES = dict(ORIGINAL_VALUES, PULSE_SERVER='unix:/run/world-clock019/pulse020/native')


def environment():
    return dict(os.environ, **VALUES)


def apply():
    os.environ.update(VALUES)
