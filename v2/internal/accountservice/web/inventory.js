import { loadInventory, moveItem, destiny } from './inventory-api.mjs';
import { slots, rarityNames, matches, columnItems, canDrop, bungieImage } from './inventory-model.mjs';

const $ = id => document.getElementById(id);
const grid = $('inventory-grid'), dialog = $('item-dialog');
const csrf = document.querySelector('meta[name="csrf-token"]').content;
let snapshot = null, items = new Map(), busy = false, loading = false, request = 0, controller, selected, dragging;
const el = (tag, text = '', cls = '') => {
  const node = document.createElement(tag); node.textContent = text; if (cls) node.className = cls; return node;
};
function status(message, error = false) { $('status').textContent = message; $('status').classList.toggle('error', error); }
function toggleBusy(value) {
  busy = value; grid.classList.toggle('busy', value);
  for (const id of ['environment', 'membership', 'refresh', 'move-item', 'equip-item', 'lock-item']) $(id).disabled = value;
}
async function responseBody(response) {
  if (response.status === 401) throw new Error('Your session has expired. Sign in again to continue.');
  const text = await response.text();
  let data; try { data = JSON.parse(text); } catch { throw new Error(text || 'The server returned an unexpected response.'); }
  if (!response.ok || (data.ErrorCode !== undefined && data.ErrorCode !== 1)) { const error = new Error(data.Message || 'The request could not be completed.'); error.status = response.status; throw error; }
  return data;
}
async function load(announce = true) {
  const environment = $('environment').value;
  if (!environment) { status('No game environments are configured.', true); return; }
  const serial = ++request;
  controller?.abort(); controller = new AbortController(); loading = true;
  if (announce) status('Refreshing inventory…');
  try {
    const signal = controller.signal;
    const data = await loadInventory((method, path, payload) => apiRequest(environment, method, path, payload, signal), $('membership').value);
    if (serial !== request) return;
    snapshot = data; items = new Map(data.items.map(item => [item.itemInstanceId, item]));
    const account = $('membership'); account.replaceChildren();
    for (const a of data.accounts) { const option = el('option', a.name); option.value = a.membershipId; account.append(option); }
    account.value = data.membershipId || ''; $('account-field').hidden = data.accounts.length < 2;
    render();
    if (announce) status(`Updated ${new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })} · ${data.items.length} items`);
    return true;
  } catch (err) {
    if (err.name !== 'AbortError' && serial === request) {
      status(err.message, true);
      if (!snapshot) { $('empty').hidden = false; $('empty').textContent = 'Inventory could not be loaded. Try Refresh, or visit Account to check your links.'; }
    }
  } finally { if (serial === request) loading = false; }
}
function card(item) {
  const button = el('button', '', `item tier-${Number(item.tierType) || 0}${item.isEquipped ? ' equipped' : ''}`);
  button.type = 'button'; button.dataset.item = item.itemInstanceId;
  const power = item.primaryStat?.value;
  button.title = `${item.name} · ${rarityNames[item.tierType] || 'Unknown'} · ${item.typeName || item.bucket}${power ? ` · ${power}` : ''}${item.isEquipped ? ' · Equipped' : ''}`;
  button.setAttribute('aria-label', button.title);
  const fallback = el('span', item.name.split(/\s+/).slice(0, 2).map(s => s.slice(0, 1)).join(''), 'fallback');
  const src = bungieImage(item.icon);
  if (src) {
    const img = document.createElement('img'); img.src = src; img.alt = ''; img.loading = 'lazy'; img.draggable = false;
    img.addEventListener('error', () => img.replaceWith(fallback), { once: true }); button.append(img);
  } else button.append(fallback);
  button.append(el('span', item.stackSize > 1 ? `×${item.stackSize}` : power ?? '', 'power'));
  if (item.locked) button.append(el('span', 'L', 'locked'));
  button.draggable = Boolean(item.canTransfer || item.canEquip);
  button.addEventListener('click', () => { if (!busy) showItem(item.itemInstanceId); });
  button.addEventListener('dragstart', event => {
    if (busy) { event.preventDefault(); return; }
    dragging = item.itemInstanceId;
    event.dataTransfer.setData('text/plain', item.itemInstanceId); event.dataTransfer.effectAllowed = 'move'; button.classList.add('dragging');
  });
  button.addEventListener('dragend', () => { dragging = null; button.classList.remove('dragging'); document.querySelectorAll('.drop-active').forEach(n => n.classList.remove('drop-active')); });
  return button;
}
function dropZone(node, destination, slot, equip = false) {
  node.addEventListener('dragover', event => {
    if (!busy && canDrop(items.get(dragging), destination, slot, equip)) {
      event.preventDefault(); event.stopPropagation(); event.dataTransfer.dropEffect = 'move'; node.classList.add('drop-active');
    }
  });
  node.addEventListener('dragleave', event => { if (!node.contains(event.relatedTarget)) node.classList.remove('drop-active'); });
  node.addEventListener('drop', event => {
    event.preventDefault(); event.stopPropagation(); node.classList.remove('drop-active');
    const item = items.get(event.dataTransfer.getData('text/plain'));
    if (busy || !canDrop(item, destination, slot, equip)) return;
    perform(api => moveItem(api, snapshot, item, destination, equip), `${item.name} ${equip ? 'equipped' : 'moved'}.`);
  });
}
function header(character) {
  const base = character.characterBase;
  const head = el('section', '', 'column-head');
  const title = el('div', '', 'character-title'), identity = el('div');
  identity.append(el('h2', ['Titan', 'Hunter', 'Warlock'][base.classType] || 'Guardian'), el('small', `${character.raceName || 'Guardian'} · Level ${character.characterLevel}`));
  const light = el('div', `✦ ${base.powerLevel}`, 'light'); light.append(el('small', 'Light'));
  title.append(identity, light); head.append(title);
  const stats = el('div', '', 'character-stats');
  const names = { STAT_INTELLECT: 'Intellect', STAT_DISCIPLINE: 'Discipline', STAT_STRENGTH: 'Strength', STAT_ARMOR: 'Armor', STAT_AGILITY: 'Agility', STAT_RECOVERY: 'Recovery' };
  for (const [key, label] of Object.entries(names)) { if (base.stats?.[key]?.value !== undefined) stats.append(el('span', `${label} ${base.stats[key].value}`)); }
  stats.append(el('span', `Grimoire ${base.grimoireScore || 0}`), el('span', character.characterLevel >= 40 ? 'Max level' : `${Math.floor(character.percentToNextLevel || 0)}% to next level`)); head.append(stats);
  const progress = document.createElement('progress'); progress.className = 'xp-bar'; progress.max = 100; progress.value = character.characterLevel >= 40 ? 100 : character.percentToNextLevel || 0; progress.setAttribute('aria-label', 'Progress to next level'); head.append(progress);
  return head;
}
function render() {
  grid.replaceChildren(); $('empty').hidden = true;
  if (!snapshot.characters.length && !snapshot.items.length) {
    $('empty').hidden = false;
    $('empty').replaceChildren(el('p', snapshot.linkRequired ? 'Link your RPCN account to see your Guardians.' : 'No Guardians in this environment yet. Create one in game or import from Bungie.'));
    const link = el('a', 'Open Account'); link.href = '/account'; $('empty').append(link); return;
  }
  grid.style.setProperty('--characters', snapshot.characters.length);
  for (const c of snapshot.characters) grid.append(header(c));
  const vault = el('section', '', 'column-head vault'); vault.append(el('h2', 'Vault'));
  const vaultItems = snapshot.items.filter(i => i.container === 'vault');
  const stats = el('div', '', 'character-stats'); stats.append(el('span', `${vaultItems.length} items stored`));
  for (const currency of snapshot.currencies || []) stats.append(el('span', `${currency.value.toLocaleString()} ${currency.name || 'currency'}`));
  vault.append(stats);
  const counts = { primary: 0, helmet: 0, material: 0 };
  for (const item of vaultItems) counts[['primary', 'special', 'heavy'].includes(item.bucket) ? 'primary' : ['helmet', 'gauntlets', 'chest', 'legs', 'class_item', 'artifact'].includes(item.bucket) ? 'helmet' : 'material']++;
  const capacity = el('div', '', 'character-stats');
  for (const [key, label] of [['primary', 'Weapons'], ['helmet', 'Armor'], ['material', 'General']]) capacity.append(el('span', `${label} ${counts[key]}/${snapshot.vaultCapacities?.[key] ?? '—'}`));
  vault.append(capacity); grid.append(vault);
  const columns = [...snapshot.characters.map(c => c.characterBase.characterId), 'vault'];
  const rows = [['postmaster', 'Postmaster'], ...slots];
  for (const [slot, label] of rows) {
    const groups = columns.map(column => columnItems(snapshot.items, column, slot));
    if (!groups.some(group => group.length) && !slots.slice(0, 10).some(([key]) => key === slot)) continue;
    grid.append(el('h3', label, 'row-title'));
    columns.forEach((column, index) => {
      const cell = el('div', '', `slot-cell${column === 'vault' ? ' vault' : ''}`);
      cell.dataset.destination = column; cell.dataset.slot = slot;
      cell.setAttribute('aria-label', `${column === 'vault' ? 'Vault' : ['Titan', 'Hunter', 'Warlock'][snapshot.characters[index].characterBase.classType]} ${label}`);
      dropZone(cell, column, slot);
      const group = groups[index];
      const equippable = column !== 'vault' && slot !== 'postmaster' && (group.some(i => i.canEquip) || slots.slice(0, 10).some(([key]) => key === slot));
      if (equippable) {
        const zone = el('div', '', 'equip-zone'); zone.dataset.equip = 'true'; zone.append(el('span', 'Equipped', 'slot-label'));
        const equipped = group.find(item => item.isEquipped); if (equipped) zone.append(card(equipped)); else zone.append(el('span', '—', 'slot-empty'));
        dropZone(zone, column, slot, true); cell.append(zone);
      }
      const list = el('div', '', 'item-list');
      for (const item of group.filter(i => !equippable || !i.isEquipped)) list.append(card(item));
      if (!list.childElementCount) list.append(el('span', column === 'vault' ? 'Empty' : 'No spare items', 'slot-empty'));
      cell.append(list); grid.append(cell);
    });
  }
  applySearch();
}
function applySearch() {
  let count = 0;
  for (const node of grid.querySelectorAll('.item')) {
    const match = matches(items.get(node.dataset.item), $('search').value); node.classList.toggle('non-match', !match); if (match) count++;
  }
  $('search-count').textContent = $('search').value.trim() ? `${count} of ${items.size} match` : '';
}
function showItem(id) {
  selected = id; const item = items.get(id); if (!item) return;
  const detail = $('item-detail'); detail.replaceChildren();
  detail.append(el('h2', item.name)); detail.firstChild.id = 'item-title';
  detail.append(el('p', `${rarityNames[item.tierType] || 'Unknown'} · ${item.typeName || item.bucket}${item.primaryStat ? ` · ${item.primaryStat.value} ${['primary', 'special', 'heavy'].includes(item.bucket) ? 'Attack' : 'Defense'}` : ''}`));
  if (item.isEquipped) detail.append(el('p', 'Moving this item equips a usable replacement from this character’s inventory.'));
  if (!item.canTransfer) detail.append(el('p', 'This item cannot be transferred.'));
  const destination = $('destination'); destination.replaceChildren();
  for (const c of snapshot.characters) { const option = el('option', `${['Titan', 'Hunter', 'Warlock'][c.characterBase.classType]} · Level ${c.characterLevel} · ${c.characterBase.powerLevel} Light`); option.value = c.characterBase.characterId; destination.append(option); }
  const vault = el('option', 'Vault'); vault.value = 'vault'; destination.append(vault);
  destination.value = item.container === 'vault' ? snapshot.characters[0]?.characterBase.characterId || 'vault' : item.characterId;
  $('item-error').textContent = ''; updateActions(); if (!dialog.open) dialog.showModal();
}
function updateActions() {
  const item = items.get(selected); if (!item) return;
  $('move-item').disabled = busy || !canDrop(item, $('destination').value, item.bucket);
  $('equip-item').disabled = busy || !canDrop(item, $('destination').value, item.bucket, true) || (item.isEquipped && item.characterId === $('destination').value);
  $('lock-item').disabled = busy || !snapshot.characters.length;
  $('lock-item').textContent = item.locked ? 'Unlock' : 'Lock';
}
async function apiRequest(environment, method, path, payload = {}, signal) {
  const params = new URLSearchParams({ environment, path });
  let response;
  if (method === 'GET') {
    for (const [key, value] of Object.entries(payload)) params.set(key, value);
    response = await fetch(`/inventory/api?${params}`, { credentials: 'same-origin', signal });
  } else {
    params.set('csrf', csrf); params.set('payload', JSON.stringify(payload));
    response = await fetch('/inventory/api', { method, credentials: 'same-origin', body: params, signal });
  }
  const result = await responseBody(response);
  result.deliveryDeferred = response.headers.get('X-Ad-Astra-Delivery') === 'deferred';
  return result;
}
async function perform(action, message) {
  if (busy) return;
  toggleBusy(true); controller?.abort(); ++request; loading = false;
  let error, deferred = false;
  try {
    const environment = $('environment').value;
    await action(async (method, path, payload) => {
      const response = await apiRequest(environment, method, path, payload);
      deferred ||= response.deliveryDeferred; return response;
    });
  } catch (err) { error = err; }
  // Refresh even on failure: a network interruption does not establish whether
  // an API call committed. Never optimistically duplicate or remove an item.
  const refreshed = await load(false); toggleBusy(false);
  status(!refreshed ? `${error ? error.message : message} Refresh failed; refresh again to confirm the current inventory.` : error ? `${error.message} Inventory refreshed; earlier steps may have completed.` : message + (deferred ? ' Saved; in-game delivery is pending.' : ''), Boolean(error) || !refreshed);
  if (dialog.open) { if (items.has(selected)) { showItem(selected); if (error) $('item-error').textContent = error.message; } else dialog.close(); }
}
$('search').addEventListener('input', applySearch);
$('refresh').addEventListener('click', () => { if (!busy) load(); });
$('environment').addEventListener('change', () => { if (busy) return; snapshot = null; items.clear(); grid.replaceChildren(); $('membership').replaceChildren(); dialog.close(); load(); });
$('membership').addEventListener('change', () => { if (busy) return; snapshot = null; items.clear(); grid.replaceChildren(); dialog.close(); load(); });
$('destination').addEventListener('change', updateActions);
for (const [id, equip] of [['move-item', false], ['equip-item', true]]) $(id).addEventListener('click', () => {
  const item = items.get(selected); if (item) perform(api => moveItem(api, snapshot, item, $('destination').value, equip), `${item.name} ${equip ? 'equipped' : 'moved'}.`);
});
$('lock-item').addEventListener('click', () => {
  const item = items.get(selected); if (!item) return;
  const characterId = item.container === 'vault' ? snapshot.characters[0]?.characterBase.characterId : item.characterId;
  perform(api => api('POST', `${destiny}SetLockState/`, { membershipType: 2, characterId, itemId: item.itemInstanceId, state: !item.locked }), `${item.name} ${item.locked ? 'unlocked' : 'locked'}.`);
});
setInterval(() => { if (!document.hidden && !busy && !loading && !dragging && !dialog.open) load(false); }, 30000);
document.addEventListener('visibilitychange', () => { if (!document.hidden && !busy && !loading && !dialog.open) load(false); });
load();
