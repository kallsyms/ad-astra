const form = document.getElementById('import-form');
if (form) {
  const characters = form.elements.character, environment = form.elements.environment, shadnet = form.elements.shadnet;
  const submit = document.getElementById('import-submit'), notice = document.getElementById('import-availability');
  const options = [...characters.options].map(option => ({ label: option.text, value: option.value, source: JSON.parse(option.value) }));
  const sourceKey = source => JSON.stringify([source.membershipType, source.membershipId, source.characterId]);
  let controller, serial = 0, ready = false;
  async function refresh() {
    const current = ++serial, selected = characters.value;
    controller?.abort(); controller = new AbortController();
    ready = false; submit.disabled = true; characters.disabled = true;
    characters.replaceChildren(); notice.textContent = 'Checking import availability…';
    try {
      const response = await fetch(`/imports/status?${new URLSearchParams({ environment: environment.value })}`, { credentials: 'same-origin', signal: controller.signal });
      if (!response.ok) throw new Error('Could not check import availability. Try Refresh.');
      const body = await response.json();
      if (body.ErrorCode !== 1) throw new Error(body.Message || 'Could not check import availability. Try Refresh.');
      if (current !== serial) return;
      const imported = new Set(body.Response.imports.map(sourceKey));
      for (const option of options.filter(option => !imported.has(sourceKey(option.source)))) characters.add(new Option(option.label, option.value));
      if ([...characters.options].some(option => option.value === selected)) characters.value = selected;
      const link = JSON.parse(shadnet.value);
      const account = body.Response.accounts.find(a => a.shadnetIssuer === link.issuer && a.shadnetUserId === link.user_id);
      if (!account) throw new Error('shadNet account is no longer linked. Refresh the page.');
      const full = account.characterCount >= account.characterLimit;
      const name = environment.selectedOptions[0].text;
      notice.textContent = full ? `This shadNet account already has ${account.characterLimit} characters in ${name}. Delete a character before importing another.`
        : !characters.options.length ? `All of these characters have already been imported into ${name}.` : `${account.characterCount} of ${account.characterLimit} character slots used in ${name}.`;
      ready = !full && characters.options.length > 0;
      submit.disabled = !ready; characters.disabled = !ready;
    } catch (error) {
      if (error.name !== 'AbortError' && current === serial) notice.textContent = error.message;
    }
  }
  environment.addEventListener('change', refresh);
  shadnet.addEventListener('change', refresh);
  document.getElementById('import-refresh').addEventListener('click', refresh);
  form.addEventListener('submit', event => { if (!ready) event.preventDefault(); else { ready = false; submit.disabled = true; notice.textContent = 'Importing character…'; } });
  refresh();
}
