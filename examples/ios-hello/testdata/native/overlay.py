"""Prepare temporary sources and resources. Keep the example and driver intact."""

import base64
import json
import plistlib
import sys
from pathlib import Path

here = Path(__file__).resolve().parent
source = here.parents[1]
repo = source.parents[1]
out = Path(sys.argv[1]).resolve()
app = out / "TNProbe.app"

info = plistlib.loads((source / "Info.plist").read_bytes())
info["CFBundleIdentifier"] = sys.argv[2]
info["CFBundleExecutable"] = "TNProbe"
info["CFBundleName"] = info["CFBundleDisplayName"] = "TN Probe"
info["TNProbeBuild"] = out.name
(app / "Info.plist").write_bytes(plistlib.dumps(info))
# The exact 1×1 bitmap distinguishes a local image from a retained symbol.
(app / "probe.png").write_bytes(base64.b64decode(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
))


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise SystemExit(f"Expected one occurrence of {old!r} in ios-hello")
    return text.replace(old, new)


# Reuse the example's live event handlers and template. Expose only the
# additional image and secure input state required by the native assertions.
main = (source / "main.go").read_text()
main = replace_once(main, "app.Run(ui, s)", "runProbe(app, s)")
for marker, name in [
    ('class="flex flex-col gap-3 p-4 bg-slate-50 dark:bg-slate-900"', "root"),
    ('on:click="greet"', "greet"),
    ('on:click="reset"', "reset"),
    ('>{{.Greeting}}</span>', "greeting"),
    ('>{{.Count}} calls</span>', "count"),
    ('>Status: {{.SyncLabel}}</span>', "status"),
    ('progress="{{.Pct}}"', "progress"),
    ('checked="{{.AutoSync}}"', "switch"),
]:
    main = replace_once(main, marker, f' id="probe-{name}" {marker}')
main = replace_once(main, "<input class=", (
    '<textarea id="probe-editor" class="text-sm h-10"/>\n'
    '    <img id="probe-image" key="picture" class="w-8 h-8 text-rose-500" src="{{.ProbeSource}}"/>\n'
    '    <input id="probe-name" key="name" type="{{.ProbeType}}" class='
))
(out / "main.go").write_text(main)
(out / "overlay.json").write_text(json.dumps({"Replace": {
    str(source / "main.go"): str(out / "main.go"),
    str(source / "probe_ios.go"): str(here / "probe.go"),
    str(repo / "probe_lookup_ios.go"): str(here / "bridge/lookup.go"),
}}))

host = (source / "main.m").read_text()
host = replace_once(host, "TailNativeStart();", """TailNativeStart();
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 800 * NSEC_PER_MSEC), dispatch_get_main_queue(), ^{
            runProbe(self.window);
        });""")
(out / "probe_host.m").write_text('#import "native.h"\n' + host)
