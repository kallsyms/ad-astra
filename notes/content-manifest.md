# Content manifest generation

> Historical PS3 research. For the PS4 build and current service configuration, see the [PS4 port notes](ps4-port.md).

The normal server generates its PS3 manifest from
`internal/manifest/content/ps3-51273.json`, embedded in the binary. This is typed
content metadata: 35 platform entitlement records, 855 ordered package
registrations, and the manifest GUID. It has no runtime dependency on captures,
the working directory, or a local RPCS3 install.

`internal/manifest.Document` models the optional signed envelope and the content.
`Content` contains namespaces, entitlements, packages, content-file entries and
GUID. The default has no explicit namespace or content-file entries. Base
namespace `d00000bb` and update namespace `a0000001` are already known to the
client. Other package namespaces must be declared by a namespace or entitlement
record. Registration order and all patch dependencies are preserved. The normal
manifest deliberately excludes installed revisions not in this registration set;
see `progress_logs/2026-09-26-cosmodrome-source-recovery.md`.

The signed envelope contains two little-endian uint32 fields (version 1 and
`Unknown04 = 0`) followed by a 256-byte RSA signature. Native `00c05174` verifies
RSA-PSS with SHA256, MGF1-SHA256 and a 16-byte salt. It signs the serialized
protobuf body, not the envelope. The public verification key at native
`012b8160` is stored as PEM; the signature is a named hexadecimal cryptographic
field in the metadata. Neither is a private key. The server verifies the
signature against the generated content before returning it and cannot sign
modified metadata. A one-off comparison reproduced every byte of the original
52,344-byte response, including the valid signature.

Native descriptor `013c9df0` supplies collection capacities of 64 namespaces,
64 entitlements, 1,325 packages and 800 content files. Package fields are the
namespace, relative package filename, package ID and package header identity.
Entitlement `Unknown04`, `UnknownAC`, and `UnknownB0` retain native offset names;
the precise policy for those members remains unresolved. The B0 flag participates
in the native package-registration availability condition. PSN content IDs are
modeled through both nested license records. The optional store product ID is
separate from the license content ID. Other platform license branches are
rejected explicitly until decoded. Namespace fields 3/4 and content-file field 2
retain protobuf field-number names; their scalar/string boundaries are known,
but their policy semantics are not.

`-content-manifest-file` accepts typed catalog JSON or structurally supported
signed/unsigned manifest protobuf. Input is validated and serialized from its
fields. Unsupported fields, duplicates, invalid namespace references, oversized
collections, malformed signatures and unauthenticated signed edits fail. HTTP
returns 500 on invalid configuration instead of an empty successful response.
Custom GUIDs must remain consistent with the client's configured manifest token.
`-content-base-url` and `-content-path` still configure SignOn routing independently.

`-package-dir` is an explicit unsigned synthesis mode, with
`-package-namespace` selecting base or update namespace. It retains every patch
revision in the chosen locale and rejects unreadable package headers. It does
not run implicitly. Unsigned content still requires the already documented
client signature-bypass configuration; this work adds no patch and makes no
claim that unmodified clients accept unsigned content. Use a reviewed registration
view, not every installed package, unless changing the selected content is intended.

The old Docker compose manifest arguments, capture mounts and runtime-fixture
bundle are still awaiting the scheduled deployment cleanup. Remove the explicit
manifest-file argument to use the embedded default; custom deployments can mount
only a normalized catalog. Historical capture artifacts remain offline evidence.
