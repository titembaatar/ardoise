const basket = new Map();
const notes  = new Map();

function basketKey(itemId, variantId) { return `${itemId}:${variantId ?? 0}`; }
function fmt(cents) { return (cents / 100).toFixed(2) + ' €'; }

function setQtyClass(el, qty) {
  el.classList.toggle('text-accent', qty > 0);
  el.classList.toggle('text-dim',    qty === 0);
}

function getAvailableAddons(itemId, variantId) {
  const vid    = variantId ?? 0;
  const tray   = document.getElementById(`note-${itemId}-${vid}`);
  if (!tray) return [];
  const prefix = `addon-qty-${itemId}-${vid}-`;
  return [...tray.querySelectorAll(`[id^="${prefix}"]`)]
    .map(el => el.id.slice(prefix.length)).filter(Boolean);
}

function setQty(itemId, variantId, name, price, delta) {
  const key  = basketKey(itemId, variantId);
  const prev = basket.get(key);
  const qty  = Math.max(0, (prev?.qty ?? 0) + delta);

  if (qty === 0) {
    basket.delete(key);
  } else {
    basket.set(key, {
      itemId, variantId, name, price, qty,
      note:            prev?.note ?? notes.get(key) ?? '',
      addons:          prev?.addons ?? new Map(),
      availableAddons: prev?.availableAddons ?? getAvailableAddons(itemId, variantId),
    });
  }

  const pickerQty = document.getElementById(`qty-${itemId}-${variantId ?? 0}`);
  if (pickerQty) { pickerQty.textContent = qty; setQtyClass(pickerQty, qty); }

  syncSheet();

  const container = document.getElementById('basket-items');
  const itemEl    = container.querySelector(`[data-key="${key}"]`);
  if (qty === 0) {
    itemEl?.remove();
  } else if (!prev) {
    container.appendChild(createBasketItem(key, basket.get(key)));
  } else if (itemEl) {
    itemEl.querySelector('.bsk-qty').textContent = qty;
  }
}

function setNote(itemId, variantId, value) {
  const key = basketKey(itemId, variantId);
  const e   = basket.get(key);
  if (e) e.note = value.trim(); else notes.set(key, value.trim());
}

function setAddonQty(itemId, variantId, addonName, delta) {
  const key = basketKey(itemId, variantId);
  const e   = basket.get(key);
  if (!e) return;
  const qty = Math.max(0, (e.addons.get(addonName) ?? 0) + delta);
  qty ? e.addons.set(addonName, qty) : e.addons.delete(addonName);
  const el = document.getElementById(`addon-qty-${itemId}-${variantId ?? 0}-${addonName}`);
  if (el) { el.textContent = qty; setQtyClass(el, qty); }
}

function syncSheet() {
  const vals  = [...basket.values()];
  const qty   = vals.reduce((s, i) => s + i.qty, 0);
  const total = vals.reduce((s, i) => s + i.price * i.qty, 0);

  document.getElementById('basket-count').textContent = qty + (qty !== 1 ? ' articles' : ' article');
  document.getElementById('basket-total').textContent = fmt(total);
  document.getElementById('btn-send').disabled = !qty;

  const sheet = document.getElementById('basket-sheet');
  if (!qty) {
    sheet.classList.remove('has-items', 'open');
  } else if (!sheet.classList.contains('has-items')) {
    requestAnimationFrame(() => {
      sheet.style.setProperty('--peek-h', document.getElementById('basket-bar').offsetHeight + 'px');
      sheet.classList.add('has-items');
    });
  }
}

function createBasketItem(key, entry) {
  const el = document.getElementById('tpl-basket-item').content.cloneNode(true).firstElementChild;
  el.dataset.key = key;
  el.querySelector('.bsk-name').textContent  = entry.name;
  el.querySelector('.bsk-price').textContent = fmt(entry.price);
  el.querySelector('.bsk-qty').textContent   = entry.qty;
  el.querySelector('[data-action="note"]').value = entry.note || '';

  const addonList = el.querySelector('.bsk-addons');
  (entry.availableAddons || []).forEach(name => {
    const ae = document.getElementById('tpl-basket-addon').content.cloneNode(true).firstElementChild;
    ae.dataset.addon = name;
    ae.querySelector('.bsk-addon-name').textContent = name;
    const qty   = entry.addons.get(name) ?? 0;
    const qtyEl = ae.querySelector('[data-role="qty"]');
    qtyEl.textContent = qty;
    setQtyClass(qtyEl, qty);
    addonList.appendChild(ae);
  });

  if (!addonList.children.length) addonList.remove();
  if (entry.note || entry.addons.size > 0) el.querySelector('.bsk-tray').classList.remove('hidden');

  return el;
}

document.getElementById('basket-items').addEventListener('click', e => {
  const btn   = e.target.closest('[data-action]');
  if (!btn) return;
  const item  = btn.closest('[data-key]');
  if (!item) return;
  const key   = item.dataset.key;
  const entry = basket.get(key);
  if (!entry) return;

  switch (btn.dataset.action) {
    case 'tray':
      item.querySelector('.bsk-tray').classList.toggle('hidden');
      break;

    case 'inc':
    case 'dec':
      setQty(entry.itemId, entry.variantId, entry.name, entry.price,
        btn.dataset.action === 'inc' ? 1 : -1);
      break;

    case 'addon-inc':
    case 'addon-dec': {
      const addonEl   = btn.closest('[data-addon]');
      const addonName = addonEl.dataset.addon;
      const delta     = btn.dataset.action === 'addon-inc' ? 1 : -1;
      setAddonQty(entry.itemId, entry.variantId, addonName, delta);
      const qtyEl = addonEl.querySelector('[data-role="qty"]');
      const qty   = entry.addons.get(addonName) ?? 0;
      qtyEl.textContent = qty;
      setQtyClass(qtyEl, qty);
      if (qty > 0) item.querySelector('.bsk-tray').classList.remove('hidden');
      break;
    }
  }
});

document.getElementById('basket-items').addEventListener('input', e => {
  const input = e.target.closest('[data-action="note"]');
  if (!input) return;
  const key   = input.closest('[data-key]').dataset.key;
  const entry = basket.get(key);
  if (!entry) return;
  entry.note = input.value;
  const [id, vid] = key.split(':');
  const pickerNote = document.querySelector(`#note-${id}-${vid} input[type=text]`);
  if (pickerNote) pickerNote.value = input.value;
});

function toggleBasketSheet() {
  if (!basket.size) return;
  document.getElementById('basket-sheet').classList.toggle('open');
}

let touchY = 0;
function sheetTouchStart(e) { touchY = e.touches[0].clientY; }
function sheetTouchEnd(e) {
  const dy    = e.changedTouches[0].clientY - touchY;
  const sheet = document.getElementById('basket-sheet');
  if      (dy < -40) { sheet.classList.add('open');    e.preventDefault(); } // swipe up
  else if (dy >  40) { sheet.classList.remove('open'); e.preventDefault(); } // swipe down
}

async function submitRound() {
  const data     = document.getElementById('round-data');
  const pathMatch = window.location.pathname.match(/^\/tabs\/(\d+)\/rounds\/new/);
  const tabId    = pathMatch ? parseInt(pathMatch[1]) : 0;
  const tabName  = new URLSearchParams(window.location.search).get('name') || '';
  const waiterId = parseInt(data.dataset.waiterId) || parseInt(new URLSearchParams(window.location.search).get('waiter_id'));

  const items = [...basket.values()].map(v => ({
    item_id:    v.itemId,
    item_name:  v.name,
    price:      v.price,
    variant_id: v.variantId,
    quantity:   v.qty,
    note:       (v.note || '').trim() || null,
    addons:     [...(v.addons || new Map()).entries()].map(([name, qty]) => ({ name, quantity: qty })),
  }));

  const btn = document.getElementById('btn-send');
  btn.disabled = true; btn.textContent = '…';

  const isNew    = tabId === 0;
  const url      = isNew ? '/api/rounds' : `/api/tabs/${tabId}/rounds`;
  const clientId = 'temp-' + crypto.randomUUID();
  const payload  = isNew
    ? { tab_name: tabName, waiter_id: waiterId, items, client_id: clientId }
    : { waiter_id: waiterId, items, client_id: clientId };
  const body = JSON.stringify(payload);

  try {
    const res = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body });
    if (res.ok) {
      sessionStorage.setItem('toast', 'Tournée envoyée');
      sessionStorage.setItem('toast-type', 'success');
      window.location.href = '/';
    } else {
      alert("Erreur lors de l'envoi. Réessayez.");
      btn.disabled = false; btn.textContent = 'Envoyer';
    }
  } catch {
    await window.offlineQueue.enqueueAction(
      isNew ? 'create_tab_round' : 'create_round',
      { ...payload, tabId: isNew ? null : tabId }
    );
    sessionStorage.setItem('toast', 'Tournée mise en attente');
    sessionStorage.setItem('toast-type', 'info');
    window.location.href = '/';
  }
}

document.addEventListener('htmx:afterSwap', () => {
  basket.forEach((v, _) => {
    const vid = v.variantId ?? 0;
    const qty = document.getElementById(`qty-${v.itemId}-${vid}`);
    if (qty) { qty.textContent = v.qty; setQtyClass(qty, v.qty); }
    const note = document.querySelector(`#note-${v.itemId}-${vid} input[type=text]`);
    if (note && v.note) note.value = v.note;
    v.addons?.forEach((q, name) => {
      const el = document.getElementById(`addon-qty-${v.itemId}-${vid}-${name}`);
      if (el) { el.textContent = q; setQtyClass(el, q); }
    });
  });
});
