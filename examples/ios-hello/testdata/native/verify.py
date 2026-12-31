"""Require an exact native trace for the app build under test."""

import argparse
import plistlib
from pathlib import Path

CHECKS = """
host.active-main input.plain focus.accepted focus.ready controls.mounted
image.symbol image.symbol-tint state.initial focus.position focus.caret
viewport.initial viewport.insets viewport.resize viewport.restore
dynamic-type.label-button dynamic-type.editors dynamic-type.restore
state.change-greet-progress focus.after-greet state.switch-and-focus
fixture.png image.reused-local-png image.inherited-tint image.empty-cleared
image.symbol-restored image.missing-cleared focus.after-image-patches
input.plain-to-secure input.secure-model input.detached-event-ignored
input.secure-focus input.secure-submit input.secure-to-plain
state.reset reuse.siblings list.window list.recycle list.anchor
""".split()

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("app", type=Path, help="TNProbe.app that was installed")
parser.add_argument("report", type=Path, help="Documents/tn-probe.txt or captured console")
args = parser.parse_args()
info = plistlib.loads((args.app / "Info.plist").read_bytes())
start = f"START {info['CFBundleIdentifier']} {info['TNProbeBuild']} iOS "
events = []
for line in args.report.read_text(errors="replace").splitlines():
    _, marker, event = line.partition("TN_PROBE ")
    if marker:
        events.append(event.strip())

if not events or not events[0].startswith(start):
    parser.error(f"expected {start!r} at start of trace")
if int(events[0][len(start):].split(".")[0]) < 17:
    CHECKS = [name for name in CHECKS if not name.startswith("dynamic-type.")]
expected = [f"OK {name}" for name in CHECKS] + [f"PASS checks={len(CHECKS)}"]
for index, wanted in enumerate(expected, 1):
    if index >= len(events):
        parser.error(f"trace ended before {wanted!r}")
    if events[index] != wanted:
        parser.error(f"expected {wanted!r}, got {events[index]!r}")
if len(events) != len(expected) + 1:
    parser.error("unexpected events after PASS")
print("TN_PROBE VERIFIED", events[0], events[-1])
