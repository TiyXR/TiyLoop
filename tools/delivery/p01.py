"""Fetch one P01 candidate into an OCI layout or export it offline."""

import argparse
import ast
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile


ROOT = Path(__file__).resolve().parents[2]
REPO = "ghcr.io/tiyxr/loopforge-p01"
UPSTREAM = "86bcbcd7cc033f259ff92d69694b8f1561e48445"
MYSQL_DIGEST = "sha256:5f6879400661ce93f2d9080c9855cb8b3e2a65b1a509986abb21e78f44268b00"
RUN = r"https://github\.com/TiyXR/LoopForge/actions/runs/[0-9]+/attempts/[0-9]+"
DIGEST = r"sha256:[0-9a-f]{64}"


def git(*args):
    return subprocess.check_output(["git", "--no-lazy-fetch", *args], cwd=ROOT)


def revisions(parent=None):
    if parent is None:
        parent = git("rev-parse", "--verify", "HEAD^{commit}").decode().strip()
    elif not re.fullmatch(r"[0-9a-f]{40}", parent) or git("cat-file", "-t", parent).strip() != b"commit":
        raise ValueError("Expected the full 40-character TiyLoop commit SHA for --parent")
    entry = git("ls-tree", parent, "--", "integrations/loopforge").decode().strip()
    match = re.fullmatch(r"160000 commit ([0-9a-f]{40})\tintegrations/loopforge", entry)
    if not match:
        raise ValueError("Missing LoopForge gitlink in the parent commit")
    return parent, match[1]


class Cache:
    def __init__(self, version, candidate, cache, regctl):
        if not re.fullmatch(r"[0-9]+(?:\.[0-9]+){3}", version) or not re.fullmatch(DIGEST, candidate):
            raise ValueError("Expected A.B.C.P and the exact sha256:... candidate manifest digest")
        self.root = Path(cache).resolve()
        self.tool = Path(regctl).resolve()
        self.version = version
        self.candidate = candidate

    def run(self, *args, stdout=subprocess.PIPE):
        return subprocess.run([self.tool, *args], cwd=self.root, stdout=stdout, check=True).stdout

    def ref(self, name):
        # Stay in the layout itself. Windows drive letters and spaces break ocidir URIs.
        return f"ocidir://.:{self.version}-{name}-{self.candidate[7:]}"

    def load(self, source=None, parent=None):
        def resolve(name, digest):
            if not re.fullmatch(DIGEST, digest):
                raise ValueError(f"Invalid {name} manifest digest")
            ref = self.ref(name)
            if source:
                self.run("image", "copy", "--force-recursive", f"{source}@{digest}", ref)
            if self.run("image", "digest", ref).decode().strip() != digest:
                raise ValueError(f"Unexpected {name} manifest digest")
            return ref

        parent, fork = revisions(parent)
        guide = git("show", f"{parent}:tools/delivery/INSTALL.md")
        if not guide.strip():
            raise ValueError(f"Empty INSTALL.md at {parent}")
        ref = resolve("candidate", self.candidate)
        data = json.loads(self.run("artifact", "get", "--file", "candidate.json", ref))
        if (set(data) != {"schema", "fork", "upstream", "platform", "run", "components"}
                or type(data["schema"]) is not int or data["schema"] != 1 or data["fork"] != fork
                or data["upstream"] != UPSTREAM or data["platform"] != "linux/amd64"
                or not re.fullmatch(RUN, data["run"])):
            raise ValueError(f"Expected a P01 linux/amd64 build for gitlink {fork}")
        parts = data["components"]
        tags = {"loopforge": f"tiyloop/loopforge:sha-{fork}", "mysql": "mysql:8.4.13.1"}
        if not isinstance(parts, dict) or set(parts) != {"install", *tags}:
            raise ValueError("Unexpected P01 components")
        for name, part in parts.items():
            fields = {"digest", "bytes", "tag", "id"} if name in tags else {"digest", "bytes"}
            if set(part) != fields or type(part["bytes"]) is not int or part["bytes"] <= 0:
                raise ValueError(f"Invalid {name} component")
            if name == "mysql" and part["digest"] != MYSQL_DIGEST:
                raise ValueError("Unexpected MySQL digest")
            if name in tags and (part["tag"] != tags[name] or not re.fullmatch(DIGEST, part["id"])):
                raise ValueError(f"Invalid {name} tag or image ID")
            ref = resolve(name, part["digest"])
            manifest = json.loads(self.run("manifest", "get", ref, "--format", "raw-body"))
            config = manifest["config"]
            size = config["size"] + sum(layer["size"] for layer in manifest["layers"])
            if size != part["bytes"]:
                raise ValueError(f"Unexpected {name} component size")
            if name in tags:
                image = json.loads(self.run("image", "inspect", ref, "--format", "raw-body"))
                if (part["id"] != config["digest"]
                        or f"{image['os']}/{image['architecture']}" != data["platform"]):
                    raise ValueError(f"Unexpected {name} image ID or platform")
        record = dict(data, parent=parent, gitlink=fork, upstream_tag="v0.4.6",
                      candidate=self.candidate, version=self.version)
        return record, guide


def fetch(version, candidate, cache, regctl, source=REPO, parent=None):
    layout = Cache(version, candidate, cache, regctl)
    layout.root.mkdir(parents=True, exist_ok=True)
    if (layout.root / "oci-layout").is_file():
        layout.run("tag", "ls", "ocidir://.")
    elif any(layout.root.iterdir()):
        raise ValueError("Use an empty directory or an existing OCI layout for the cache")
    # Local fixture repositories are relative to the layout's parent.
    layout.load(source.replace("ocidir://./", "ocidir://../", 1), parent=parent)


def export_image(layout, directory, name, part):
    path = directory / f"{name}.tar"
    layout.run("image", "export", "--name", part["tag"], layout.ref(name), path)
    with tarfile.open(path) as archive:
        entry, = json.load(archive.extractfile("manifest.json"))
        manifest, = json.load(archive.extractfile("index.json"))["manifests"]
        prefix = "docker.io/library/" if name == "mysql" else "docker.io/"
        if (manifest["digest"] != part["digest"] or entry["RepoTags"] != [prefix + part["tag"]]
                or entry["Config"] != "blobs/" + part["id"].replace(":", "/")):
            raise ValueError(f"Unexpected Docker references in {path.name}")


def sha256(path):
    with path.open("rb") as file:
        return hashlib.file_digest(file, "sha256").hexdigest()


def kylin_configure(install_tar):
    """Read the single Python block used by LoopForge v0.4.6 without executing it."""
    with tarfile.open(install_tar) as archive:
        scripts = [m for m in archive if m.name == "scripts/configure.sh"]
        if len(scripts) != 1 or not scripts[0].isfile():
            raise ValueError("Expected one regular scripts/configure.sh in install.tar")
        lines = archive.extractfile(scripts[0]).readlines()
    header = [b"#!/usr/bin/env bash\n", b"set -euo pipefail\n",
              b'cd "$(dirname "$0")/.."\n', b"""python3 - "$@" <<'PY'\n"""]
    body = b"".join(lines[4:-1])
    if (lines[:4] != header or lines[-1] != b"PY\n" or lines.count(b"PY\n") != 1
            or lines.count(header[-1]) != 1 or not body.strip()):
        raise ValueError("Unexpected Python block in scripts/configure.sh")
    try:
        ast.parse(body, filename="configure.py")
    except SyntaxError as exc:
        raise ValueError("Invalid Python in scripts/configure.sh") from exc
    return body


def export(version, candidate, cache, regctl, output, parent=None, *, kylin=False):
    layout = Cache(version, candidate, cache, regctl)
    output = Path(output).absolute()
    if output.exists() or output.is_symlink():
        raise FileExistsError(f"Output already exists: {output}")
    if output.resolve().is_relative_to(layout.root):
        raise ValueError("Choose an output directory outside the shared cache")
    record, guide = layout.load(parent=parent)
    if kylin and b"configure.py" not in guide:
        raise ValueError("The selected parent has no Kylin installation instructions")
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix=".p01-", dir=output.parent) as temp:
        stage = Path(temp)
        with (stage / "install.tar").open("wb") as file:
            layout.run("artifact", "get", "--file", "install.tar", layout.ref("install"), stdout=file)
        if kylin:
            (stage / "configure.py").write_bytes(kylin_configure(stage / "install.tar"))
            record["install_mode"] = "kylin"
        for name in ("loopforge", "mysql"):
            export_image(layout, stage, name, record["components"][name])
        (stage / "INSTALL.md").write_bytes(guide)
        files = record["files"] = {
            path.name: {"bytes": path.stat().st_size, "sha256": sha256(path)}
            for path in sorted(stage.iterdir())
        }
        info = stage / "version.json"
        info.write_text(json.dumps(record, indent=2) + "\n", encoding="utf-8", newline="\n")
        sums = "".join(f"{item['sha256']}  {name}\n" for name, item in files.items())
        sums += f"{sha256(info)}  version.json\n"
        (stage / "SHA256SUMS").write_text(sums, encoding="ascii", newline="\n")
        package = sha256(stage / "SHA256SUMS")
        stage.rename(output)
    print(f"{package}  SHA256SUMS")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=["fetch", "export"])
    parser.add_argument("--version", required=True, metavar="A.B.C.P")
    parser.add_argument("--candidate", required=True, metavar="sha256:DIGEST")
    parser.add_argument("--parent", metavar="SHA", help="Full TiyLoop commit SHA (default: HEAD)")
    parser.add_argument("--cache", required=True, type=Path)
    parser.add_argument("--regctl", required=True, type=Path)
    parser.add_argument("--output", type=Path, help="New directory for export only")
    parser.add_argument("--kylin", action="store_true", help="Export the upstream configuration file for Kylin")
    args = parser.parse_args()
    if (args.command == "export") != bool(args.output):
        parser.error("--output is required for export and invalid for fetch")
    if args.kylin and args.command != "export":
        parser.error("--kylin is available only for export")
    try:
        if args.command == "fetch":
            fetch(args.version, args.candidate, args.cache, args.regctl, parent=args.parent)
        else:
            export(args.version, args.candidate, args.cache, args.regctl, args.output,
                   parent=args.parent, kylin=args.kylin)
    except (OSError, ValueError, TypeError, KeyError, subprocess.CalledProcessError, tarfile.TarError) as exc:
        parser.exit(1, f"P01 {args.command} failed: {exc}\n")


if __name__ == "__main__":
    main()
