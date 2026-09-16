// Inventory client: only public Bungie-compatible endpoints and response shapes.
// The injected transport holds OAuth credentials; it has no inventory logic.
export const destiny = '/D1/Platform/Destiny/';
export const membershipsPath = '/D1/Platform/User/GetMembershipsForCurrentUser/';
const bucketNames = new Map(Object.entries({ primary: 1498876634, special: 2465295065, heavy: 953998645, helmet: 3448274439, gauntlets: 3551918588, chest: 14239492, legs: 20886954, class_item: 1585787867, subclass: 3284755031, ghost: 4023194814, artifact: 434908299, shader: 2973005342, emblem: 4274335291, ship: 284967655, vehicle: 2025709351, horn: 3796357825, emote: 3054419239, material: 3865314626, consumable: 1469714392, quest: 1801258597, bounty: 2197472680, mission: 375726501 }).map(([name, hash]) => [hash, name]));
const raceNames = { 3887404748: 'Human', 2803282938: 'Awoken', 898834093: 'Exo' };

export async function loadInventory(api, requestedMembership = '') {
  const response = await api('GET', membershipsPath);
  const accounts = response.Response.destinyMemberships.filter(a => a.membershipType === 2).map(a => ({ membershipId: a.membershipId, name: a.displayName }));
  const membershipId = accounts.find(a => a.membershipId === requestedMembership)?.membershipId || accounts[0]?.membershipId || '';
  if (!membershipId) return { accounts, membershipId, characters: [], items: [], currencies: [] };
  const account = (await api('GET', `${destiny}2/Account/${membershipId}/`)).Response.data;
  const characters = account.characters.map(c => ({ ...c, raceName: raceNames[c.characterBase.raceHash] || 'Guardian' }));
  const inventories = await Promise.all([
    ...characters.map(c => api('GET', `${destiny}2/Account/${membershipId}/Character/${c.characterBase.characterId}/Inventory/Summary/`, { definitions: 'true' })),
    api('GET', `${destiny}2/MyAccount/Vault/Summary/`, { membershipId, definitions: 'true' }),
  ]);
  const items = [], definitions = {}, buckets = {};
  for (const [index, response] of inventories.entries()) {
    const defs = response.Response.definitions || {};
    Object.assign(definitions, defs.items); Object.assign(buckets, defs.buckets);
    for (const item of response.Response.data.items) {
      const def = defs.items?.[item.itemHash];
      const bucket = bucketNames.get(item.bucketHash) || 'other';
      const container = item.location === 2 ? 'vault' : item.location === 4 ? 'postmaster' : item.isEquipped ? 'equipped' : 'backpack';
      items.push({ ...item, name: def?.itemName || `Item ${item.itemHash}`, icon: def?.icon || '', typeName: def?.itemTypeName || '', tierType: def?.tierType || 0, classType: def?.classType ?? 3,
        characterId: characters[index]?.characterBase.characterId || '', container, bucket,
        canTransfer: Boolean(def && !def.nonTransferrable && !['quest', 'bounty'].includes(bucket) && container !== 'postmaster'),
      });
    }
  }
  const currencies = (account.inventory.currencies || []).map(c => ({ ...c, itemHash: c.itemHash, name: definitions[c.itemHash]?.itemName || '' }));
  return { accounts, membershipId, characters, items, currencies, vaultCapacities: { primary: buckets[4046403665]?.itemCount, helmet: buckets[3003523923]?.itemCount, material: buckets[138197802]?.itemCount } };
}

export async function moveItem(api, snapshot, item, destination, equip = false) {
  const equippedHere = destination === item.characterId && item.container !== 'vault';
  const mutation = (action, i, characterId, extra = {}) => api('POST', `${destiny}${action}/`, { membershipType: 2, itemId: i.itemInstanceId, characterId, ...extra });
  if (!equippedHere) {
    if (item.isEquipped) {
      const character = snapshot.characters.find(c => c.characterBase.characterId === item.characterId);
      const candidates = snapshot.items.filter(i => i.itemInstanceId !== item.itemInstanceId && i.characterId === item.characterId && i.container === 'backpack' && i.bucket === item.bucket && i.canEquip
        && (i.classType === 3 || i.classType === character.characterBase.classType) && (i.equipRequiredLevel || 0) <= character.characterLevel)
        .sort((a, b) => (b.primaryStat?.value || 0) - (a.primaryStat?.value || 0));
      let replaced = false;
      for (const candidate of candidates) {
        try { await mutation('EquipItem', candidate, item.characterId); replaced = true; break; }
        catch (error) {
          // Only retry a definite validation rejection. A transport failure may
          // have committed: stop and let the caller refresh authoritative state.
          if (error.status !== 400) throw error;
        }
      }
      if (!replaced) throw new Error(`Carry another usable ${item.bucket} item before moving this equipped item.`);
    }
    const transfer = (characterId, transferToVault) => mutation('TransferItem', item, characterId, { itemReferenceHash: item.itemHash, stackSize: item.stackSize, transferToVault });
    if (item.container !== 'vault') await transfer(item.characterId, true);
    if (destination !== 'vault') await transfer(destination, false);
  }
  if (equip) await mutation('EquipItem', item, destination);
}
