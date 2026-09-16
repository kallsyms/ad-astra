import test from 'node:test';
import assert from 'node:assert/strict';
import { matches, columnItems, canDrop, movePayload, bungieImage } from '../../v2/internal/accountservice/web/inventory-model.mjs';

const gun = { itemInstanceId: '18446744073709550000', name: 'Test Rifle', typeName: 'Auto Rifle', bucket: 'primary', tierType: 5, container: 'backpack', characterId: 'alice', canTransfer: true, canEquip: true, primaryStat: { value: 280 } };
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
  assert.deepEqual(movePayload(gun, 'vault'), { itemId: gun.itemInstanceId, characterId: '', toVault: true, equip: false });
});
test('icons only use Bungie common assets', () => {
  assert.equal(bungieImage('/common/destiny_content/icons/test.jpg'), 'https://www.bungie.net/common/destiny_content/icons/test.jpg');
  assert.equal(bungieImage('//evil.example/icon.jpg'), ''); assert.equal(bungieImage('javascript:alert(1)'), '');
});
