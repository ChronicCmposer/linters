"""Module extension for the pinned unicode_properties crate.

pin.json is the single source of truth for the crate's name, version, URL,
sha256, strip_prefix, and generated BUILD content. Adapted from the
per-dependency extension pattern used by harness/strimserver.
"""

_PIN = Label("//third_party/unicode_properties:pin.json")
_HEX = "0123456789abcdef"
_VERSION_TOKEN = "{{version}}"


def _require(entry, field):
    value = entry.get(field)
    if value == None or value == "":
        fail("third_party/unicode_properties/pin.json: missing required field %r" % field)
    if type(value) != "string":
        fail("third_party/unicode_properties/pin.json: field %r must be a string" % field)
    return value


def _is_lower_hex(value):
    if value == "":
        return False
    for ch in value.elems():
        if ch not in _HEX:
            return False
    return True


def _parse_pin(entry):
    for field in ["name", "crate", "version", "url", "sha256", "strip_prefix", "build_content"]:
        _require(entry, field)
    if not entry["url"].startswith("https://"):
        fail("third_party/unicode_properties/pin.json: url %r is not https" % entry["url"])
    if len(entry["sha256"]) != 64 or not _is_lower_hex(entry["sha256"]):
        fail("third_party/unicode_properties/pin.json: sha256 %r must be 64 lowercase hex digits" % entry["sha256"])
    return entry


def _inject_version(content, version):
    count = content.count(_VERSION_TOKEN)
    if count != 1:
        fail("third_party/unicode_properties/pin.json: build_content must contain exactly one {{version}} token, found %d" % count)
    rendered = content.replace(_VERSION_TOKEN, version)
    start = rendered.find("{{")
    if start >= 0:
        end = rendered.find("}}", start + 2)
        leftover = rendered[start:end + 2] if end >= 0 else rendered[start:]
        fail("third_party/unicode_properties/pin.json: unresolved token %s" % leftover)
    return rendered


def _crate_impl(ctx):
    entry = _parse_pin(json.decode(ctx.read(ctx.attr.pin)))
    ctx.download_and_extract(
        url = entry["url"],
        sha256 = entry["sha256"],
        stripPrefix = entry["strip_prefix"],
        type = "tar.gz",
    )
    ctx.file("BUILD.bazel", _inject_version(entry["build_content"], entry["version"]))


_crate = repository_rule(
    implementation = _crate_impl,
    attrs = {
        "pin": attr.label(default = _PIN, allow_single_file = True),
    },
)


def _impl(module_ctx):
    for mod in module_ctx.modules:
        for tag in mod.tags.archive:
            _crate(name = tag.name, pin = tag.pin)


unicode_properties = module_extension(
    implementation = _impl,
    tag_classes = {
        "archive": tag_class(
            attrs = {
                "name": attr.string(mandatory = True),
                "pin": attr.label(default = _PIN, allow_single_file = True),
            },
        ),
    },
)
