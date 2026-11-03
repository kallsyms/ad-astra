"""Exact083 caller with only fresh reentry receipt/input paths and baseline ID."""
import argparse,hashlib,json,os,time
import request083 as caller
from request026 import require,validate_terminal

def send(label):
    archive = EVIDENCE / 'probe/requests-reentry1'
    archive.mkdir(exist_ok=True)
    def prior(name):
        row = json.loads((archive / (name + '.receipt.json')).read_text())
        require(row['binary_sha256'] == BINARY and row['source_digest'] == SOURCE,
                'prior receipt does not belong to this serving package')
        return row
    inspected = None if label == 'inspect' else prior('inspect')
    captured = prior('capture') if label == 'publish' else None
    native = json.loads((EVIDENCE / 'client/reentry1/client/before-publish026.json').read_text()) if label == 'publish' else None
    request = caller.build(label, "B", inspected, captured, native)
    blob = (json.dumps(request, indent=2) + '\n').encode()
    digest = hashlib.sha256(blob).hexdigest()
    # Exclusive archive is the durable once boundary, including write uncertainty.
    with (archive / (label + '.json')).open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    active = EVIDENCE / 'probe/request.json'
    if active.exists():
        require(any(active.read_bytes() == p.read_bytes() for p in archive.glob('*.json')
                    if not p.name.endswith('.receipt.json')), 'foreign active request')
    temporary = active.with_name(label + '.pending')
    with temporary.open('xb') as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    os.replace(temporary, active)
    journal = EVIDENCE / 'probe/receipt.jsonl'
    while time.time() < request['deadline_unix_milli'] / 1000 + 2:
        for line in journal.read_text().splitlines() if journal.exists() else []:
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get('request_sha256') != digest or row.get('status') == 'planned':
                continue
            with (archive / (label + '.receipt.json')).open('x') as output:
                output.write(json.dumps(row, indent=2) + '\n')
            validate_terminal(row, request, digest, captured['result']['baseline'] if captured else None)
            print(json.dumps(dict(status=row['status'], case_id=request['case_id'],
                                  request_sha256=digest)), flush=True)
            return
        time.sleep(.05)
    raise RuntimeError('terminal receipt absent; preserve native/recording and never resend')

if __name__ == '__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label',choices=('inspect','capture','publish'))
    parser.add_argument('phase',choices=('B',))
    args=parser.parse_args()
    caller.configure(args.phase)
    caller.prior.PREFIX += '-reentry1'
    EVIDENCE=caller.prior.EVIDENCE
    BINARY=caller.prior.BINARY
    SOURCE=caller.prior.SOURCE
    send(args.label)
