"""Check the effective Cargo configuration before building native archives."""

import json
import sys


def setting_names(prefix, settings):
    for name, value in settings.items():
        key = f"{prefix}.{name}"
        if isinstance(value, dict):
            yield from setting_names(key, value)
        else:
            yield key


def conflicts(config):
    # Cargo passes [env] to compilers, build scripts and nested Cargo commands.
    # Patches and source replacements can change code or paths in panic messages.
    for name in config.get("env", {}):
        yield f"env.{name}"
    for table in ("patch", "unstable"):
        yield from setting_names(table, config.get(table, {}))
    if "paths" in config:
        yield "paths"
    for table, key in (("build", "rustc-wrapper"), ("build", "rustc-workspace-wrapper"),
                       ("alias", "zigbuild"), ("resolver", "lockfile-path")):
        if key in config.get(table, {}):
            yield f"{table}.{key}"
    if "replace-with" in config.get("source", {}).get("crates-io", {}):
        yield "source.crates-io.replace-with"

    # Include package and build script overrides.
    yield from setting_names("profile.release", config.get("profile", {}).get("release", {}))

    # A target table can supply a linker or replace a dependency's build script.
    for target, settings in config.get("target", {}).items():
        for name, value in settings.items():
            if isinstance(value, dict) and value:
                yield from setting_names(f"target.{target}.{name}", value)
            elif name == "linker" or value == {}:
                yield f"target.{target}.{name}"


if __name__ == "__main__":
    try:
        keys = list(conflicts(json.load(sys.stdin)))
    except (ValueError, TypeError, AttributeError):
        sys.exit("native archive error: cannot read Cargo configuration")
    for key in keys:
        print(f"native archive error: conflicting Cargo setting {key}", file=sys.stderr)
    sys.exit(bool(keys))
