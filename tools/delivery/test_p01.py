"""Set REGCTL to verified regctl v0.12.0 and run python -B -m unittest tools.delivery.test_p01."""

from contextlib import ExitStack, redirect_stdout
from hashlib import sha256
from io import BytesIO, StringIO
import json
import os
from pathlib import Path
import subprocess
import tarfile
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from . import p01


SOURCE = "ocidir://./source"
PYTHON_BODY = b"\nraise AssertionError('Do not execute during packaging')\n\n"


def blob(layout, digest):
    return layout / "blobs" / "sha256" / digest.removeprefix("sha256:")


def size(directory):
    return sum(p.stat().st_size for p in directory.rglob("*") if p.is_file())


class Delivery(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.regctl = Path(os.environ["REGCTL"]).resolve(strict=True)
        base = p01.ROOT / "artifacts/verification/p01"
        base.mkdir(parents=True, exist_ok=True)
        cls.root = root = Path(cls.enterClassContext(TemporaryDirectory(dir=base)))
        cls.enterClassContext(patch.dict(os.environ, REGCTL_CONFIG=str(root / "regctl.json"),
                                         DOCKER_CONFIG=str(root / "docker")))
        cls.parent, cls.fork = p01.revisions()

        def run(*args):
            return subprocess.check_output([cls.regctl, *args], cwd=root, text=True).strip()

        def component(name, tag=None):
            digest = run("image", "digest", f"{SOURCE}:{name}")
            manifest = json.loads(blob(root / "source", digest).read_bytes())
            config = manifest["config"]
            result = dict(digest=digest, bytes=config["size"] + sum(x["size"] for x in manifest["layers"]))
            if tag:
                result.update(tag=tag, id=config["digest"])
            return result

        def add_layer(name, parent="empty"):
            (root / "layer" / name).write_text(name)
            run("image", "mod", f"{SOURCE}:{parent}", "--layer-add", "dir=layer",
                "--create", f"{SOURCE}:{name}")
            (root / "layer" / name).unlink()

        def put(name, file, media):
            run("artifact", "put", f"{SOURCE}:{name}", "--file-title", "--file", file,
                "--file-media-type", media, "--artifact-type", f"application/vnd.tiyloop.{file.split('.')[0]}.v1")
            return component(name)

        (root / "layer").mkdir()
        run("image", "create", "--platform", "linux/amd64", f"{SOURCE}:empty")
        add_layer("mysql")
        mysql = component("mysql", "mysql:8.4.13.1")
        cls.enterClassContext(patch.object(p01, "MYSQL_DIGEST", mysql["digest"]))
        add_layer("base")
        cls.cases = {}
        for i, letter in enumerate("ABC"):
            if letter != "C":  # Only the installer changes from A to B.
                script = (b"#!/usr/bin/env bash\nset -euo pipefail\n"
                          b'cd "$(dirname "$0")/.."\n'
                          b"""python3 - "$@" <<'PY'\n""" + PYTHON_BODY + b"PY\n")
                if letter == "B":
                    script += b"echo changed\n"  # Kylin cannot omit extra shell steps.
                with tarfile.open(root / "install.tar", "w") as archive:
                    item = tarfile.TarInfo("scripts/configure.sh")
                    item.size = len(script)
                    archive.addfile(item, BytesIO(script))
                install = put("install" + letter, "install.tar", "application/x-tar")
            if letter != "B":  # Only the application layer changes from B to C.
                add_layer(letter, "base")
                app = component(letter, "tiyloop/loopforge:sha-" + cls.fork)
            data = dict(schema=1, upstream=p01.UPSTREAM, fork=cls.fork, platform="linux/amd64",
                        run="https://github.com/TiyXR/LoopForge/actions/runs/1/attempts/1",
                        components=dict(install=install, loopforge=app, mysql=mysql))
            (root / "candidate.json").write_text(json.dumps(data))
            digest = put("candidate" + letter, "candidate.json", "application/json")["digest"]
            cls.cases[letter] = (f"0.1.0.{i}", digest, data)

    def layers(self, component):
        path = blob(self.root / "source", component["digest"])
        return [layer["digest"] for layer in json.loads(path.read_bytes())["layers"]]

    def required(self, letter):
        _, digest, data = self.cases[letter]
        digests = {digest, *(c["digest"] for c in data["components"].values())}
        for ref in list(digests):
            manifest = json.loads(blob(self.root / "source", ref).read_bytes())
            digests.update(item["digest"] for item in [manifest["config"], *manifest["layers"]])
        return {d.removeprefix("sha256:") for d in digests}

    def fetch(self, cache, letter):
        version, digest, data = self.cases[letter]
        # Withhold every cached payload at the source. A second read would now fail.
        reused = 0
        with ExitStack() as stack:
            for part in data["components"].values():
                for layer in self.layers(part):
                    if blob(cache, layer).exists():
                        path = blob(self.root / "source", layer)
                        reused += path.stat().st_size
                        held = path.rename(path.with_suffix(".held"))
                        stack.callback(held.rename, path)
            p01.fetch(version, digest, cache, self.regctl, SOURCE)
        return reused

    def export_cli(self, version, digest, cache, output, *options):
        args = ["p01.py", "export", "--version", version, "--candidate", digest, "--cache", str(cache),
                "--output", str(output), "--regctl", str(self.regctl), *options]
        with patch("sys.argv", args), redirect_stdout(StringIO()) as log:
            p01.main()
        return log.getvalue().strip()

    def check_output(self, cache, letter, *options):
        version, digest, data = self.cases[letter]
        with TemporaryDirectory(dir=self.root) as target:
            out = Path(target) / "package"
            log = self.export_cli(version, digest, cache, out, *options)
            files = {p.name: p.read_bytes() for p in out.iterdir()}
        sums = files.pop("SHA256SUMS")
        self.assertEqual(log, sha256(sums).hexdigest() + "  SHA256SUMS")
        self.assertCountEqual(sums.decode().splitlines(),
                              [sha256(v).hexdigest() + "  " + k for k, v in files.items()])
        record = json.loads(files["version.json"])
        payload = ("install.tar", "mysql.tar", "loopforge.tar", "INSTALL.md")
        if "--kylin" in options:
            payload += ("configure.py",)
            self.assertEqual(record.pop("install_mode"), "kylin")
            self.assertEqual(files["configure.py"], PYTHON_BODY)
        self.assertEqual(set(files), {*payload, "version.json"})
        expected = {k: dict(sha256=sha256(files[k]).hexdigest(), bytes=len(files[k])) for k in payload}
        self.assertEqual(record, dict(data, candidate=digest, version=version, parent=self.parent,
                                      gitlink=self.fork, upstream_tag="v0.4.6", files=expected))
        for name, part in data["components"].items():
            layers = self.layers(part)
            if name == "install":
                self.assertEqual(files["install.tar"], blob(self.root / "source", layers[0]).read_bytes())
                continue
            with tarfile.open(fileobj=BytesIO(files[name + ".tar"])) as archive:
                entry, = json.load(archive.extractfile("manifest.json"))
                prefix = "docker.io/library/" if name == "mysql" else "docker.io/"
                self.assertEqual(entry["RepoTags"], [prefix + part["tag"]])
                actual = [sha256(archive.extractfile(x).read()).hexdigest()
                          for x in [entry["Config"], *entry["Layers"]]]
                self.assertEqual(["sha256:" + x for x in actual], [part["id"], *layers])
        return len(sums) + sum(map(len, files.values()))

    def test_versions(self):
        for sequence in ("AABC", "ACA"):
            cache = self.root / sequence
            retained = set()
            for step, letter in enumerate(sequence):
                before = size(cache / "blobs")
                reused = self.fetch(cache, letter)
                added = size(cache / "blobs") - before
                required = self.required(letter)
                retained.update(required)
                self.assertEqual({p.name for p in (cache / "blobs/sha256").iterdir()}, retained)
                self.assertEqual(bool(reused), step != 0)
                self.assertEqual(added == 0, letter in sequence[:step])
                package = self.check_output(cache, letter)
                print(json.dumps(dict(synthetic=sequence, step=step, version=letter, new_blob_bytes=added,
                                      full_blob_bytes=sum(blob(cache, d).stat().st_size for d in required),
                                      withheld_bytes=reused, cache_bytes=size(cache), package_bytes=package)))

    def test_kylin(self):
        cache = self.root / "kylin"
        self.fetch(cache, "A")
        self.check_output(cache, "A", "--kylin")
        self.fetch(cache, "B")
        version, digest, _ = self.cases["B"]
        output = self.root / "unsupported"
        with self.assertRaisesRegex(ValueError, "Unexpected Python block"):
            p01.export(version, digest, cache, self.regctl, output, kylin=True)
        self.assertFalse(output.exists())
        self.assertFalse(list(self.root.glob(".p01-*")))

    def test_historical_parent(self):
        cache = self.root / "history"
        old, current = self.parent, "c" * 40
        version, digest, _ = self.cases["A"]
        output = self.root / "rebuilt"
        guide = b"Instructions at the earlier commit\n"
        missing_link = False
        git = p01.git

        # Simulate HEAD advancing to a different gitlink without changing the checkout.
        def history(*args):
            if args[0] == "rev-parse":
                return current.encode()
            if args == ("cat-file", "-t", current):
                return b"commit"
            if args[:2] == ("ls-tree", current):
                return f"160000 commit {'0' * 40}\tintegrations/loopforge".encode()
            if args[:2] == ("ls-tree", old) and missing_link:
                return b""
            if args == ("show", f"{current}:tools/delivery/INSTALL.md"):
                return b"Current instructions\n"
            if args == ("show", f"{old}:tools/delivery/INSTALL.md"):
                if guide is None:
                    raise subprocess.CalledProcessError(128, "git show")
                return guide
            return git(*args)

        with patch.object(p01, "git", side_effect=history):
            p01.fetch(version, digest, cache, self.regctl, SOURCE, parent=old)
            for wrong in (None, current, old[:8]):
                with self.assertRaises(ValueError):
                    p01.export(version, digest, cache, self.regctl, output, parent=wrong)
                self.assertFalse(output.exists())
            with self.assertRaisesRegex(ValueError, "Kylin installation instructions"):
                p01.export(version, digest, cache, self.regctl, output, parent=old, kylin=True)
            self.assertFalse(output.exists())
            self.export_cli(version, digest, cache, output, "--parent", old)
            record = json.loads((output / "version.json").read_bytes())
            self.assertEqual((record["parent"], record["gitlink"]), (old, self.fork))
            self.assertEqual((output / "INSTALL.md").read_bytes(), guide)
            self.assertEqual(record["files"]["INSTALL.md"]["sha256"], sha256(guide).hexdigest())
            guide = None
            missing = self.root / "missing-guide"
            with self.assertRaises(subprocess.CalledProcessError):
                p01.export(version, digest, cache, self.regctl, missing, parent=old)
            self.assertFalse(missing.exists())
            missing_link = True
            with self.assertRaisesRegex(ValueError, "Missing LoopForge gitlink"):
                p01.export(version, digest, cache, self.regctl, missing, parent=old)
            self.assertFalse(missing.exists())

    def test_damaged_index_preserves_cache(self):
        cache = self.root / "damaged"
        self.fetch(cache, "A")
        index = cache / "index.json"

        def contents():
            return {p: (p.stat().st_mtime_ns, sha256(p.read_bytes()).digest())
                    for p in cache.rglob("*") if p.is_file()}

        for invalid in (None, b"{"):
            if invalid is None:
                index.unlink()
            else:
                index.write_bytes(invalid)
            before = contents()
            with self.assertRaises(subprocess.CalledProcessError) as failure:
                self.fetch(cache, "C")
            self.assertEqual(failure.exception.cmd[1:], ["tag", "ls", "ocidir://."])
            self.assertEqual(contents(), before)

    def test_rejections_and_recovery(self):
        cache = self.root / "faults"
        self.fetch(cache, "A")
        version, digest, data = self.cases["A"]
        output = self.root / "incomplete"

        def reject(error, candidate=digest):
            with self.assertRaises(error):
                p01.export(version, candidate, cache, self.regctl, output)
            self.assertFalse(output.exists())
            self.assertFalse(list(self.root.glob(".p01-*")))

        reject(subprocess.CalledProcessError, self.cases["B"][1])
        with patch.object(p01, "MYSQL_DIGEST", data["components"]["install"]["digest"]):
            reject(ValueError)
        with patch.object(p01, "revisions", return_value=(self.parent, "0" * 40)):
            reject(ValueError)
        with patch.object(p01, "export_image", side_effect=KeyboardInterrupt):
            reject(KeyboardInterrupt)
        for name in ("loopforge", "install"):
            path = blob(cache, self.layers(data["components"][name])[-1])
            original = path.read_bytes()
            path.unlink()
            reject(subprocess.CalledProcessError)
            path.write_bytes(bytes([original[0] ^ 1]) + original[1:])
            reject(subprocess.CalledProcessError)
            path.unlink()
            self.fetch(cache, "A")
            self.assertEqual(path.read_bytes(), original)
            print(json.dumps(dict(synthetic="repair", component=name, restored_bytes=len(original))))
        self.check_output(cache, "A")
