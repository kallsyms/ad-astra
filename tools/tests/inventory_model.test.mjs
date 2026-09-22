import test from 'node:test';
import assert from 'node:assert/strict';
import { matches, columnItems, canDrop, bungieImage } from '../../v2/internal/accountservice/web/inventory-model.mjs';

const gun = { itemInstanceId: '18446744073709550000', name: 'Test Rifle', typeName: 'Auto Rifle', bucket: 'primary', tierType: 5, container: 'backpack', characterId: 'alice', canTransfer: true, equippable: true, canEquip: true, primaryStat: { value: 280 } };
test('search dims by name, type, rarity and power without removing items', () => {
  assert.ok(matches(gun, 'LEGENDARY rifle 280')); assert.ok(!matches(gun, 'exotic'));
  assert.ok(matches(gun, '   '));
});
test('vault ownership and postmaster do not duplicate items across columns', () => {
  const vault = { ...gun, container: 'vault' }, post = { ...gun, container: 'postmaster' };
  assert.equal(columnItems([vault, post], 'alice', 'primary').length, 0);
  assert.equal(columnItems([vault, post], 'vault', 'primary').length, 1);
  assert.equal(columnItems([vault, post], 'alice', 'postmaster').length, 1);
});
test('drag only targets matching slots; self-equip allowed; nontransferables stay put', () => {
  assert.ok(canDrop(gun, 'bob', 'primary'));
  assert.ok(!canDrop(gun, 'bob', 'heavy'));
  assert.ok(!canDrop(gun, 'alice', 'primary'));
  assert.ok(canDrop(gun, 'alice', 'primary', true));
  assert.ok(!canDrop({ ...gun, canTransfer: false }, 'vault', 'primary'));
  assert.ok(!canDrop({ ...gun, container: 'postmaster' }, 'bob', 'primary'));
});
test('icons only use Bungie common assets', () => {
  assert.equal(bungieImage('/common/destiny_content/icons/test.jpg'), 'https://www.bungie.net/common/destiny_content/icons/test.jpg');
  assert.equal(bungieImage('//evil.example/icon.jpg'), ''); assert.equal(bungieImage('javascript:alert(1)'), '');
});

// Exercise the actual client sequencing against a recording public API transport.
import { moveItem, loadInventory, destiny, membershipsPath } from '../../v2/internal/accountservice/web/inventory-api.mjs';
const sourceCharacter = { characterBase: { characterId: 'alice', classType: 0 }, characterLevel: 40 };
const spare = { ...gun, itemInstanceId: 'spare', classType: 3, isEquipped: false };
const equipped = { ...gun, itemHash: 123, stackSize: 1, classType: 3, container: 'equipped', isEquipped: true };
test('character-to-character drag uses replacement equip, two transfers, then destination equip', async () => {
  const calls = [];
  await moveItem(async (...args) => calls.push(args), { characters: [sourceCharacter], items: [equipped, spare] }, equipped, 'bob', true);
  assert.deepEqual(calls.map(c => c[1]), ['EquipItem', 'TransferItem', 'TransferItem', 'EquipItem'].map(a => `${destiny}${a}/`));
  assert.deepEqual(calls[1][2], { membershipType: 2, characterId: 'alice', itemId: gun.itemInstanceId, itemReferenceHash: 123, stackSize: 1, transferToVault: true });
  assert.equal(calls[2][2].characterId, 'bob'); assert.equal(calls[2][2].transferToVault, false);
  assert.equal(calls[3][2].itemId, gun.itemInstanceId);
});
test('same-character equip calls EquipItem without transferring; vault pull calls TransferItem once', async () => {
  const calls = [], api = async (...args) => calls.push(args);
  await moveItem(api, {}, gun, 'alice', true);
  assert.equal(calls.length, 1); assert.equal(calls[0][1], `${destiny}EquipItem/`);
  calls.length = 0;
  await moveItem(api, {}, { ...gun, container: 'vault' }, 'bob');
  assert.equal(calls.length, 1); assert.equal(calls[0][1], `${destiny}TransferItem/`);
});
test('failed vault pull stops before equip and does not guess whether to roll back', async () => {
  const calls = [];
  const api = async (...args) => { calls.push(args); if (calls.length === 2) throw new Error('destination full'); };
  await assert.rejects(moveItem(api, {}, { ...gun, stackSize: 1 }, 'bob', true), /destination full/);
  assert.equal(calls.length, 2); assert.ok(calls.every(c => c[1] === `${destiny}TransferItem/`));
});
test('ambiguous replacement equip never attempts another mutation', async () => {
  let calls = 0;
  const api = async () => { calls++; throw new Error('network interrupted'); };
  await assert.rejects(moveItem(api, { characters: [sourceCharacter], items: [equipped, spare, { ...spare, itemInstanceId: 'spare2' }] }, equipped, 'vault'), /network interrupted/);
  assert.equal(calls, 1);
});
test('reads definition bucket names and vault groups from public API responses', async () => {
  const calls = [];
  const itemBucket = 424242, vaultBucket = 989898;
  const api = async (method, path, params) => {
    calls.push(path);
    if (path === membershipsPath) return { Response: { destinyMemberships: [{ membershipId: '1', membershipType: 2, displayName: 'Alice' }] } };
    if (path.endsWith('/Account/1/')) return { Response: { data: { characters: [sourceCharacter], inventory: { currencies: [] } } } };
    assert.equal(params.definitions, 'true');
    const definitions = { items: { 123: { itemName: 'Public Rifle', equippable: true } },
      buckets: { [itemBucket]: { bucketName: 'primary', itemCount: 10 }, [vaultBucket]: { bucketName: 'material', itemCount: 72 } } };
    if (path.endsWith('/Vault/')) return { Response: { data: { buckets: [
      { bucketHash: vaultBucket, items: [] },
      { bucketHash: 77, items: [{ ...gun, itemHash: 123, location: 2, bucketHash: itemBucket }] },
    ] }, definitions } };
    return { Response: { data: { items: [{ ...gun, itemHash: 123, location: 1, bucketHash: itemBucket }] }, definitions } };
  };
  const result = await loadInventory(api);
  assert.equal(calls.length, 4);
  assert.ok(calls[3].endsWith('/MyAccount/Vault/'));
  assert.equal(result.items.length, 2);
  assert.equal(result.items[0].bucket, 'primary');
  assert.equal(result.items[0].characterId, 'alice');
  assert.equal(result.items[0].name, 'Public Rifle');
  assert.equal(result.items[1].container, 'vault');
  assert.equal(result.items[1].characterId, '');
  assert.equal(result.vaultGroups[0].bucket, 'material');
  assert.equal(result.vaultGroups[0].count, 0);
  assert.equal(result.vaultGroups[0].capacity, 72);
  assert.equal(result.vaultGroups[1].count, 1);
});

test('replacement selection uses current server eligibility', async () => {
  const calls = [];
  const rejected = { ...spare, itemInstanceId: 'blocked', canEquip: false, primaryStat: { value: 999 } };
  // Provider-time metadata is deliberately stale; the API's current decision
  // governs replacement selection, and mutation revalidates it.
  const allowed = { ...spare, classType: 2, equipRequiredLevel: 99 };
  await moveItem(async (...args) => calls.push(args), { characters: [sourceCharacter], items: [equipped, rejected, allowed] }, equipped, 'vault');
  assert.equal(calls[0][2].itemId, 'spare');
});

test('destination equip does not reuse source-character eligibility', () => {
  const vault = { ...gun, container: 'vault', canEquip: false };
  assert.ok(canDrop(vault, 'bob', 'primary', true));
  assert.ok(canDrop({ ...gun, canEquip: false }, 'bob', 'primary', true));
  assert.ok(!canDrop({ ...gun, canEquip: false }, 'alice', 'primary', true));
  assert.ok(!canDrop({ ...vault, equippable: false }, 'bob', 'primary', true));
  assert.ok(!canDrop(vault, 'vault', 'primary', true));
});
