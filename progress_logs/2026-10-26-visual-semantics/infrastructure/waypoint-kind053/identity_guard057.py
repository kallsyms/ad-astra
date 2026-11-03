"""Read-only preboot guard for a clone's previously qualified RPCN binding.

The lease pins a private rpcn.yml and the opaque issuer/user tuple fingerprint
from a prior verified SignOn. DisplayName and NPID are not provider IDs.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sqlite3


def provider_fingerprint(issuer,user):
    return hashlib.sha256(json.dumps([[issuer,user]]).encode()).hexdigest()


def verify(database,profile,lease):
    if hashlib.sha256(profile.read_bytes()).hexdigest()!=lease['rpcn_profile_sha256']:
        raise ValueError('RPCN profile differs from the qualified lease')
    connection=sqlite3.connect(database.resolve().as_uri()+'?mode=ro',uri=True)
    try:
        rows=connection.execute('''SELECT i.issuer,i.user_id,a.id,a.parent_key_hex,
            a.selected_character_id,c.runtime_key_hex,c.account_id
            FROM rpcn_identities i JOIN accounts a ON a.id=i.account_id
            LEFT JOIN characters c ON c.id=a.selected_character_id''').fetchall()
    finally:
        connection.close()
    matching=[row for row in rows if provider_fingerprint(row[0],row[1])==lease['provider_tuple_sha256']]
    if len(matching)!=1:
        raise ValueError('leased provider has no unique existing account binding')
    row=matching[0]
    if row[3]!=lease['account_parent_key'] or not row[4] or row[5]!=lease['character_runtime_key'] or row[6]!=row[2]:
        raise ValueError('leased provider does not own the expected selected character')
    return {'status':'qualified','provider_tuple_sha256':lease['provider_tuple_sha256'],
            'rpcn_profile_sha256':lease['rpcn_profile_sha256'],
            'account_parent_key':row[3],'character_runtime_key':row[5],
            'limit':'Preboot identity mapping only; actual authenticated native admission remains required.'}


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--db',type=Path,required=True)
    parser.add_argument('--rpcn-profile',type=Path,required=True)
    parser.add_argument('--lease',type=Path,required=True)
    args=parser.parse_args()
    print(json.dumps(verify(args.db,args.rpcn_profile,json.loads(args.lease.read_text()))))
