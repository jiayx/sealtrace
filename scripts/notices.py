"""List the Go modules actually linked into the two mobile applications."""
import os
from pathlib import Path
import subprocess


def go(*args, **env):
    return subprocess.check_output(["go", *args], env={**os.environ, **env}, text=True).strip()


deps = set()
for platform in ("android", "ios"):
    deps.update(go("list", "-deps", "-f",
                   "{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}",
                   "./cmd/sealtrace", GOOS=platform, GOARCH="arm64", CGO_ENABLED="1").splitlines())
notices = ["Third-party software included in SealTrace",
           "Go " + go("env", "GOVERSION"), (Path(go("env", "GOROOT")) / "LICENSE").read_text().strip()]
for dep in sorted(deps):
    name, directory = dep.split(" ", 1)
    notices.extend([name, (Path(directory) / "LICENSE").read_text().strip()])
    for file in ("NOTICE", "PATENTS"):
        if (path := Path(directory) / file).is_file():
            notices.append(path.read_text().strip())
notices.extend(["AndroidX, Material Components, Kotlin and kotlinx.coroutines (Android)",
                (Path("scripts") / "Apache-2.0.txt").read_text().strip()])
Path("resources/THIRD-PARTY.txt").write_text("\n\n".join(notices) + "\n")
