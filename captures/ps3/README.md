# PS3 Capture Artifacts

This directory holds small, durable artifacts captured from the hardware PS3
run so future work can use them without depending on ignored `.d1` state.

## Layout

- `traffic/`: timestamped PS3 capture runs. These include raw pcaps, DNS logs,
  decrypted HTTPS flow/chunk logs, captured HTTP objects, decrypted BAP and
  Demonware outputs, and per-run generated leaf certs.
- `analysis/`: derived BAP payload extracts and row dumps used by packet RE.
- `content/`: normalized copies of captured content files, currently the
  1.24/Taken King manifest and its HTTP headers.

## Keep Out Of Git

Do not add local root CA keys, RAP/klicense material, full game binaries,
patched EBOOT/SELF outputs, RPCS3 build trees, Ghidra project directories, or
bulk run screenshots here. Those remain local artifacts under `.d1` unless a
separate artifact-storage policy is chosen.
