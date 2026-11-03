#!/usr/bin/env python3
"""Submit exactly one owned file request; never retry an uncertain publication."""
import json,os,re,sys,time
from pathlib import Path
root=Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/holder-targets001/runtime001/evidence/probe")
request=json.load(sys.stdin)
case=request["case_id"]
if not re.fullmatch(r"[A-Za-z0-9_-]{1,100}",case):raise SystemExit("unsafe case ID")
request.setdefault("deadline_unix_milli",int((time.time()+20)*1000))
archive=root/"requests"/(case+".json")
archive.parent.mkdir(exist_ok=True)
with archive.open("x") as f:json.dump(request,f,indent=2);f.write("\n");f.flush();os.fsync(f.fileno())
tmp=root/"request.new"
tmp.write_bytes(archive.read_bytes());tmp.replace(root/"request.json")
while time.time()*1000 < request["deadline_unix_milli"]+3000:
    if (root/"receipts.jsonl").exists():
        rows=[]
        for line in (root/"receipts.jsonl").read_text().splitlines():
            try:row=json.loads(line)
            except json.JSONDecodeError:continue
            if row.get("case_id")==case and row.get("status")!="planned":rows.append(row)
        if rows:
            print(json.dumps(rows[-1],indent=2));raise SystemExit(0 if rows[-1]["status"] in ("observed","written") else 2)
    time.sleep(.2)
raise SystemExit("no terminal receipt: inspect journal/state; do not blindly retry")
