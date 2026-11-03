"""Matching display names must not substitute for a leased provider binding."""
import hashlib
import importlib.util
from pathlib import Path
import sqlite3
import tempfile
import unittest

spec=importlib.util.spec_from_file_location('guard',Path(__file__).with_name('identity_guard057.py'))
guard=importlib.util.module_from_spec(spec)
spec.loader.exec_module(guard)


class Binding(unittest.TestCase):
    def check(self,change=None):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);db=root/'fixture.sqlite';profile=root/'rpcn.yml';profile.write_bytes(b'qualified private profile placeholder')
            lease=dict(rpcn_profile_sha256=hashlib.sha256(profile.read_bytes()).hexdigest(),
                       provider_tuple_sha256=guard.provider_fingerprint('verified-issuer','opaque-user'),
                       account_parent_key='400000000abad13f',character_runtime_key='2000000011f35ec8')
            c=sqlite3.connect(db)
            c.executescript('''CREATE TABLE accounts(id TEXT,display_name TEXT,parent_key_hex TEXT,selected_character_id TEXT);
                CREATE TABLE characters(id TEXT,account_id TEXT,runtime_key_hex TEXT);
                CREATE TABLE rpcn_identities(issuer TEXT,user_id TEXT,account_id TEXT);
                INSERT INTO accounts VALUES('fixture','SameDisplayName','400000000abad13f','selected');
                INSERT INTO accounts VALUES('empty','SameDisplayName','4fffffffffffffff',NULL);
                INSERT INTO characters VALUES('selected','fixture','2000000011f35ec8');
                INSERT INTO rpcn_identities VALUES('verified-issuer','opaque-user','fixture');''')
            if change=='missing': c.execute('DELETE FROM rpcn_identities')
            if change=='wrong-account': c.execute("UPDATE rpcn_identities SET account_id='empty'")
            if change=='wrong-character': c.execute("UPDATE characters SET runtime_key_hex='2000000000000001'")
            if change=='foreign-selected': c.execute("UPDATE characters SET account_id='empty'")
            c.commit();c.close()
            if change=='profile': profile.write_bytes(b'different profile')
            before=db.read_bytes()
            if change:
                with self.assertRaises(ValueError): guard.verify(db,profile,lease)
            else:
                self.assertEqual(guard.verify(db,profile,lease)['status'],'qualified')
            self.assertEqual(db.read_bytes(),before)

    def test_qualified_and_read_only(self): self.check()
    def test_missing_binding_despite_matching_name(self): self.check('missing')
    def test_wrong_account_despite_matching_name(self): self.check('wrong-account')
    def test_wrong_selected_character(self): self.check('wrong-character')
    def test_foreign_selected_character(self): self.check('foreign-selected')
    def test_changed_profile(self): self.check('profile')


if __name__=='__main__':
    unittest.main()
