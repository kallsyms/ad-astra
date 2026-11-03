"""CPU controls for the explicitly permitted initial absent-owner shape."""
import copy
import unittest
import loading_guard190 as guard
import entry190 as entry


class Loading(unittest.TestCase):
    def setUp(self):
        # Retained180 shape: actual high-word Source operands, separate bits,
        # distinct CharacterKeys, own full owner, initially absent remote owner.
        self.sample = dict(process=[36,520613213],world=0x1030000,current=[8,0x811C9DC5,8],
            ready=False,own=dict(index=0,row=0x1040000,character=0x2000000021F35EC8,
                guardian=284918763,bit44=0,source_word4c=0xEC700000),
            other=dict(index=1,row=0x10401B0,character=0x2000000031F35EC8,
                guardian=0xFFFFFFFF,bit44=1,source_word4c=0xEC710001))
        self.handles = [284918763,0xFFFFFFFF]+[0xFFFFFFFF]*18

    def test_retained_initial_absence_is_loading_only(self):
        self.assertFalse(guard.initial_absence(self.sample['own'],self.sample['other'],284918763,self.handles))

    def test_wrong_local_owner_refuses(self):
        with self.assertRaises(guard.monitor.IdentityChanged):
            guard.initial_absence(self.sample['own'],self.sample['other'],284918764,self.handles)

    def test_unallocated_owner_with_live_mapping_refuses(self):
        self.handles[1] = 285000000
        with self.assertRaises(guard.monitor.IdentityChanged):
            guard.initial_absence(self.sample['own'],self.sample['other'],284918763,self.handles)

    def test_equal_selected_character_refuses(self):
        self.sample['other']['character'] = self.sample['own']['character']
        with self.assertRaises(guard.monitor.IdentityChanged):
            guard.initial_absence(self.sample['own'],self.sample['other'],284918763,self.handles)

    def test_initial_absence_then_qualified_owner(self):
        anchors,qualified = {},{}
        entry.accept_loading('leader',self.sample,anchors,qualified)
        self.assertFalse(qualified)
        self.sample['ready'] = True
        self.sample['other']['guardian'] = 285000000
        entry.accept_loading('leader',self.sample,anchors,qualified)
        self.assertEqual(qualified,dict(leader=285000000))

    def test_own_drift_before_remote_allocation_refuses(self):
        anchors,qualified = {},{}
        entry.accept_loading('leader',self.sample,anchors,qualified)
        self.sample['own']['guardian'] += 1
        with self.assertRaises(RuntimeError):
            entry.accept_loading('leader',self.sample,anchors,qualified)

    def test_source_drift_before_remote_allocation_refuses(self):
        anchors,qualified = {},{}
        entry.accept_loading('leader',self.sample,anchors,qualified)
        self.sample['other']['source_word4c'] += 1
        with self.assertRaises(RuntimeError):
            entry.accept_loading('leader',self.sample,anchors,qualified)

    def test_qualified_remote_replacement_or_unallocation_refuses(self):
        self.sample['ready'] = True
        self.sample['other']['guardian'] = 285000000
        for replacement in (285000001,0xFFFFFFFF):
            anchors,qualified = {},{}
            entry.accept_loading('leader',self.sample,anchors,qualified)
            changed = copy.deepcopy(self.sample)
            changed['other']['guardian'] = replacement
            changed['ready'] = replacement != 0xFFFFFFFF
            with self.assertRaises(RuntimeError):
                entry.accept_loading('leader',changed,anchors,qualified)


if __name__ == '__main__':
    unittest.main()
