"""Check the exact Sequence declaration/producer and reused native clock path."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
sys.path.insert(0, str(REPO / 'tools'))
from elf_ppc_refs import parse_sections, sign_extend


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    prior_path = BASE / 'environment/clock-anchor058/proposal058.json'
    prior = json.loads(prior_path.read_text())
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    data = elf.read_bytes()
    assert hashlib.sha256(data).hexdigest() == prior['pristine_elf_sha256']
    sections = parse_sections(data)

    def read(address, count):
        section = next(section for section in sections
                       if section.addr <= address and address + count <= section.addr + section.size)
        offset = section.offset + address - section.addr
        return data[offset:offset + count]

    def word(address):
        return int.from_bytes(read(address, 4), 'big')

    roles = ['S05_sequence_reanchors_same_clock', 'anchor_installation']
    checked = []
    for role in roles:
        span, = [span for span in prior['native_spans'] if span['role'] == role]
        raw = read(int(span['first'], 16), span['bytes'])
        assert raw.hex() == span['raw_hex']
        assert hashlib.sha256(raw).hexdigest() == span['sha256']
        checked.append({key: span[key] for key in ('role', 'first', 'end_exclusive', 'bytes', 'sha256')})
    assert word(0x1D964C) == 0x38800020
    assert word(0x1D9658) == 0x7C6407B4  # sign-extend the decoded32-bit value.
    assert word(0x1D9654) == 0x88BE0010
    assert word(0x1D9668) == 0x88BE0011
    call = word(0x1D9678)
    assert call == 0x48000CE1
    assert 0x1D9678 + sign_extend(call & 0x03FFFFFC, 26) == 0x1DA358
    header = (REPO / 'v2/internal/bap/sensor_stream_header.go').read_text()
    producer = (REPO / 'v2/internal/bap/bubble_sensors.go').read_text()
    assert 'Sequence    uint32' in header
    assert 'w.WriteUint(uint64(h.Sequence), 32)' in header
    assert 'h.Sequence = uint32(r.u(32))' in header
    assert 'parsed.Header.Epoch, parsed.Header.Sequence = b.sensorEpoch, b.sensorSequence' in producer
    assert 'b.reserveSensorSequence(time.Now())' in producer
    assert 'func (b *towerBubbleState) reserveSensorSequence(now time.Time)' in producer
    case_path = BASE / 'environment/wire-source-case-definitions.json'
    cases = json.loads(case_path.read_text())['cases']
    case = cases[2]
    assert case['id'] == 'ENV.FIELD.SensorStreamHeader.Sequence'
    assert case['source_ids'] == ['sym_01ae45533c556106cc39e07e']
    assert case['runtime_status'] == case['dynamic_status'] == 'not-run'
    value = dict(scope='Exact pending Sequence source role; no runtime/observational grade.',
        target=dict(case_id='environment::' + case['id'], source_ids=case['source_ids'],
                    owner_file=str(case_path.relative_to(REPO)), case_index=2),
        reused_native_proof=str(prior_path.relative_to(REPO)),
        reused_native_proof_sha256=hashlib.sha256(prior_path.read_bytes()).hexdigest(),
        ELF_sha256=hashlib.sha256(data).hexdigest(), checked_native_spans=checked,
        exact_join=['SensorStreamHeader.Sequence is written/read as32bits after optional ownership and before StreamStart/records.',
                    'sensorResponseAtCurrentSequence explicitly assigns the reserved b.sensorSequence into parsed.Header.Sequence before marshal.',
                    'Native1d9650 reads32bits;1d9658 sign-extends. Active+10 and matching epoch+11 gate1d9678→1da358 before records1df644.',
                    '1da358 installs the supplied clock anchor+38 with local monotonic/frame samples. This is the SAME clock installer reached byS04+190, not an alias grade transfer.'],
        limits=['Current100ms reservation cadence and command-tick reservation are server policy; no universal cadence/ordering, wrap or arbitrary sequence semantics are asserted.',
                'No live clock sample, actual epoch acceptance, timing/UI/daylight/animation counterfactual or field-value grade.',
                'The representation remains unsigned32 on the wire; the native clock call sign-extends it. Signed-range/wrap behavior stays unmeasured.',
                'S04 anchor, WorldServerTime, ActivityTimes and authored timer/reference leaves remain distinct declarations.'],
        owner_case_unchanged=case)
    args.output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), native_spans=len(checked))))


if __name__ == '__main__':
    main()
