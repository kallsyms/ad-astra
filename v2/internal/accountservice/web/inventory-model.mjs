export const rarityNames = ['Unknown', 'Basic', 'Common', 'Uncommon', 'Rare', 'Legendary', 'Exotic'];
export const slots = [
  ['primary', 'Primary weapons'], ['special', 'Special weapons'], ['heavy', 'Heavy weapons'],
  ['helmet', 'Helmets'], ['gauntlets', 'Gauntlets'], ['chest', 'Chest armor'], ['legs', 'Leg armor'],
  ['class_item', 'Class items'], ['ghost', 'Ghosts'], ['artifact', 'Artifacts'], ['subclass', 'Subclasses'],
  ['shader', 'Shaders'], ['emblem', 'Emblems'], ['ship', 'Ships'], ['vehicle', 'Sparrows'],
  ['horn', 'Horns'], ['emote', 'Emotes'], ['material', 'Materials'], ['consumable', 'Consumables'],
  ['quest', 'Quests'], ['bounty', 'Bounties'], ['mission', 'Mission items'], ['other', 'Other items'],
];
export function isPostmaster(item) { return ['postmaster', 'lost_items'].includes(item.container); }
export function matches(item, query) {
  const text = [item.name, item.typeName, item.bucket, rarityNames[item.tierType], item.isEquipped ? 'equipped' : '', item.locked ? 'locked' : '', item.primaryStat?.value].join(' ').toLowerCase();
  return query.trim().toLowerCase().split(/\s+/).every(term => text.includes(term));
}
export function columnItems(items, character, slot) {
  return items.filter(item => (character === 'vault' ? item.container === 'vault' : item.container !== 'vault' && item.characterId === character)
    && (slot === 'postmaster' ? isPostmaster(item) : !isPostmaster(item) && (slot === 'other' ? !slots.some(([name]) => name === item.bucket) : item.bucket === slot)))
    .sort((a, b) => Number(b.isEquipped) - Number(a.isEquipped) || (b.primaryStat?.value || 0) - (a.primaryStat?.value || 0) || a.name.localeCompare(b.name));
}
export function canDrop(item, destination, slot, equip = false) {
  if (!item || slot === 'postmaster' || isPostmaster(item) || (slot !== item.bucket && slot !== 'other')) return false;
  if (equip && (!item.canEquip || destination === 'vault')) return false;
  const sameCharacter = item.container !== 'vault' && item.characterId === destination;
  return equip && sameCharacter ? true : Boolean(item.canTransfer && !sameCharacter && !(item.container === 'vault' && destination === 'vault'));
}
export function movePayload(item, destination, equip = false) {
  return { itemId: item.itemInstanceId, characterId: destination === 'vault' ? '' : destination, toVault: destination === 'vault', equip };
}
export function bungieImage(path) {
  return typeof path === 'string' && path.startsWith('/common/') && !/[\\\r\n]/.test(path) ? `https://www.bungie.net${path}` : '';
}
