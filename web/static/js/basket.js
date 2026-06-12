const basket = new Map();
const notes  = new Map();

function basketKey(itemId, variantId) {
  return `${itemId}:${variantId ?? 0}`;
}

function setQty(itemId, variantId, name, price, delta, hasAddons) {
  const key = basketKey(itemId, variantId);
  const existing = basket.get(key);
  const currentQty = existing?.qty ?? 0;
  const newQty = Math.max(0, currentQty + delta);
  if (newQty === 0) {
    basket.delete(key);
  } else {
    basket.set(key, {
      itemId, variantId, name, price,
      qty:    newQty,
      note:   existing?.note ?? (notes.get(key) ?? ''),
      addons: existing?.addons ?? new Map(),
    });
  }

  const qtyEl = document.getElementById(`qty-${itemId}-${variantId ?? 0}`);
  if (qtyEl) {
    qtyEl.textContent = newQty;
    qtyEl.className = 'text-mono text-center text-lg ' + (newQty === 0 ? 'text-dim' : 'text-accent');
  }

  if (hasAddons) {
    const tray = document.getElementById(`note-${itemId}-${variantId ?? 0}`);
    if (tray) {
      if (newQty === 1 && currentQty === 0) tray.classList.remove('hidden');
      else if (newQty === 0) tray.classList.add('hidden');
    }
  }

  syncBasketBar();
}

function setAddonQty(itemId, variantId, addonName, delta) {
  const key = basketKey(itemId, variantId);
  const entry = basket.get(key);
  if (!entry) return;
  if (!entry.addons) entry.addons = new Map();
  const newQty = Math.max(0, (entry.addons.get(addonName) ?? 0) + delta);
  if (newQty === 0) entry.addons.delete(addonName);
  else entry.addons.set(addonName, newQty);
  basket.set(key, entry);

  const qtyEl = document.getElementById(`addon-qty-${itemId}-${variantId ?? 0}-${addonName}`);
  if (qtyEl) {
    qtyEl.textContent = newQty;
    qtyEl.className = 'text-mono text-center text-lg ' + (newQty === 0 ? 'text-dim' : 'text-accent');
  }
}

function setNote(itemId, variantId, value) {
  const key = basketKey(itemId, variantId);
  const entry = basket.get(key);
  if (entry) {
    entry.note = value.trim();
    basket.set(key, entry);
  } else {
    notes.set(key, value.trim());
  }
}

function syncBasketBar() {
  const items = Array.from(basket.values());
  const totalQty = items.reduce((s, i) => s + i.qty, 0);
  const totalCents = items.reduce((s, i) => s + i.price * i.qty, 0);

  const bar = document.getElementById('basket-bar');
  const sendBtn = document.getElementById('btn-send');
  if (!bar) return;

  if (totalQty === 0) {
    bar.classList.add('hidden');
    sendBtn.disabled = true;
  } else {
    bar.classList.remove('hidden');
    sendBtn.disabled = false;
    document.getElementById('basket-count').textContent = totalQty + (totalQty > 1 ? ' articles' : ' article');
    document.getElementById('basket-total').textContent = formatCents(totalCents);
  }
}

function formatCents(cents) {
  return (cents / 100).toFixed(2) + ' €';
}

async function submitRound() {
  const roundData = document.getElementById('round-data');
  const tabId = parseInt(roundData.dataset.tabId);
  const tabName = roundData.dataset.tabName;
  const waiterId = parseInt(roundData.dataset.waiterId);

  const items = Array.from(basket.values()).map(v => ({
    item_id:    v.itemId,
    variant_id: v.variantId,
    quantity:   v.qty,
    note:       v.note || null,
    addons:     v.addons
    ? Array.from(v.addons.entries()).map(([name, qty]) => ({ name, quantity: qty }))
    : [],
  }));

  const btn = document.getElementById('btn-send');
  btn.disabled = true;
  btn.textContent = '…';

  const isNewTab = tabId === 0;
  const url = isNewTab ? '/api/rounds' : `/api/tabs/${tabId}/rounds`;
  const body = isNewTab
    ? JSON.stringify({ tab_name: tabName, waiter_id: waiterId, items })
    : JSON.stringify({ waiter_id: waiterId, items });

  try {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body,
    });
    if (res.ok) {
      sessionStorage.setItem('toast', 'Tournée envoyée ✓');
      window.location.href = '/';
    } else {
      alert('Erreur lors de l\'envoi. Réessayez.');
      btn.disabled = false;
      btn.textContent = 'Envoyer';
    }
  } catch {
    alert('Erreur réseau.');
    btn.disabled = false;
    btn.textContent = 'Envoyer';
  }
}

document.addEventListener('htmx:afterSwap', () => {
  basket.forEach((v, key) => {
    const qtyEl = document.getElementById(`qty-${v.itemId}-${v.variantId ?? 0}`);
    if (qtyEl) {
      qtyEl.textContent = v.qty;
      qtyEl.className = 'text-mono text-center ' + (v.qty === 0 ? 'text-dim' : 'text-accent');
    }

    const [itemId, variantId] = key.split(':');

    const noteInput = document.querySelector(`#note-${itemId}-${variantId} input`);
    if (noteInput && v.note) noteInput.value = v.note;

    const tray = document.getElementById(`note-${itemId}-${variantId}`);
    if (tray && v.addons?.size > 0) {
      tray.classList.remove('hidden');
      v.addons.forEach((qty, addonName) => {
        const el = document.getElementById(`addon-qty-${itemId}-${variantId}-${addonName}`);
        if (el) {
          el.textContent = qty;
          el.className = 'qty-display' + (qty === 0 ? ' zero' : '');
        }
      });
    }
  });
});
