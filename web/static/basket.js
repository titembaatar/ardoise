const basket = new Map();

function basketKey(itemId, variantId) {
  return `${itemId}:${variantId ?? 0}`;
}

let expandedItemId = null;

function setActiveCategory(btn) {
  document.querySelectorAll('#cat-bar .cat-btn').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
  document.querySelectorAll('#subcat-bar .cat-btn').forEach(b => b.classList.remove('active'));
  const firstSubcat = document.querySelector('#subcat-bar .cat-btn');
  if (firstSubcat) firstSubcat.classList.add('active');
}

function setActiveSubCategory(btn) {
  document.querySelectorAll('#subcat-bar .cat-btn').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
}

function toggleVariantExpand(itemId) {
  const el = document.getElementById('variant-expand-' + itemId);
  const icon = document.getElementById('expand-icon-' + itemId);
  if (!el) return;

  if (expandedItemId && expandedItemId !== itemId) {
    const prev = document.getElementById('variant-expand-' + expandedItemId);
    const prevIcon = document.getElementById('expand-icon-' + expandedItemId);
    if (prev) prev.style.display = 'none';
    if (prevIcon) prevIcon.className = 'ph ph-caret-down';
    expandedItemId = null;
  }

  const isOpen = el.style.display !== 'none';
  el.style.display = isOpen ? 'none' : 'block';
  icon.className = isOpen ? 'ph ph-caret-down' : 'ph ph-caret-up';
  expandedItemId = isOpen ? null : itemId;
}

function updateQty(itemId, variantId, name, price, delta, hasAddons) {
  const key = basketKey(itemId, variantId);
  const existing = basket.get(key);
  const currentQty = existing ? existing.qty : 0;
  const newQty = Math.max(0, currentQty + delta);
  const note = existing ? existing.note : (notes.get(key) || '');
  const addons = existing ? existing.addons : new Map();

  if (newQty === 0) {
    basket.delete(key);
  } else {
    basket.set(key, { itemId, variantId, name, price, qty: newQty, note, addons });
  }

  const qtyEl = document.getElementById(`qty-${itemId}-${variantId ?? 0}`);
  if (qtyEl) {
    qtyEl.textContent = newQty;
    qtyEl.className = 'qty-display' + (newQty === 0 ? ' zero' : '');
  }

  if (hasAddons) {
    const trayId = `note-${itemId}-${variantId ?? 0}`;
    const tray = document.getElementById(trayId);
    if (tray) {
      if (newQty === 1 && currentQty === 0) {
        tray.style.display = 'block';
      } else if (newQty === 0) {
        tray.style.display = 'none';
      }
    }
  }

  updateBasketBar();
}

function updateBasketBar() {
  const items = Array.from(basket.values());
  const totalQty = items.reduce((s, i) => s + i.qty, 0);
  const totalCents = items.reduce((s, i) => s + i.price * i.qty, 0);

  const bar = document.getElementById('basket-bar');
  if (!bar) return;
  const countEl = document.getElementById('basket-count');
  const totalEl = document.getElementById('basket-total');
  const sendBtn = document.getElementById('btn-send');

  if (totalQty === 0) {
    bar.classList.remove('visible');
    sendBtn.disabled = true;
  } else {
    bar.classList.add('visible');
    sendBtn.disabled = false;
    countEl.textContent = totalQty + (totalQty > 1 ? ' articles' : ' article');
    totalEl.textContent = formatCents(totalCents);
  }
}

function formatCents(cents) {
  return (cents / 100).toFixed(2) + ' €';
}

async function submitRound() {
  const roundData = document.getElementById('round-data');
  const tabId = parseInt(roundData.dataset.tabId);
  const tabName = roundData.dataset.tabName;
  const waiterId = parseInt(document.getElementById('waiter-select').value);

  const items = Array.from(basket.values()).map(v => ({
    item_id: v.itemId,
    variant_id: v.variantId,
    quantity: v.qty,
    note: v.note || null,
    addons: v.addons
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
      btn.textContent = 'Envoyer ↑';
    }
  } catch(e) {
    alert('Erreur réseau.');
    btn.disabled = false;
    btn.textContent = 'Envoyer ↑';
  }
}

const notes = new Map();

function toggleNote(itemId, variantId) {
  const trayId = `note-${itemId}-${variantId ?? 0}`;
  const tray = document.getElementById(trayId);
  if (!tray) return;

  document.querySelectorAll('.note-expand').forEach(el => {
    if (el.id !== trayId) el.style.display = 'none';
  });

  const isOpen = tray.style.display !== 'none';
  tray.style.display = isOpen ? 'none' : 'block';
  if (!isOpen) {
    const input = tray.querySelector('input');
    if (input) input.focus();
  }
}

function updateNote(itemId, variantId, value) {
  const key = basketKey(itemId, variantId);
  const entry = basket.get(key);
  if (entry) {
    entry.note = value.trim();
    basket.set(key, entry);
  } else {
    notes.set(key, value.trim());
  }
}

function updateAddonQty(itemId, variantId, addonName, delta) {
  const key = basketKey(itemId, variantId);
  const entry = basket.get(key);
  if (!entry) return;

  if (!entry.addons) entry.addons = new Map();
  const current = entry.addons.get(addonName) || 0;
  const newQty = Math.max(0, current + delta);
  if (newQty === 0) {
    entry.addons.delete(addonName);
  } else {
    entry.addons.set(addonName, newQty);
  }
  basket.set(key, entry);

  const qtyEl = document.getElementById(`addon-qty-${itemId}-${variantId ?? 0}-${addonName}`);
  if (qtyEl) {
    qtyEl.textContent = newQty;
    qtyEl.className = 'qty-display' + (newQty === 0 ? ' zero' : '');
  }
}

document.addEventListener('htmx:afterSwap', () => {
  basket.forEach((v, key) => {
    const qtyEl = document.getElementById(`qty-${v.itemId}-${v.variantId ?? 0}`);
    if (qtyEl) {
      qtyEl.textContent = v.qty;
      qtyEl.className = 'qty-display' + (v.qty === 0 ? ' zero' : '');
    }

    const [itemId, variantId] = key.split(':');
    const noteInput = document.querySelector(`#note-${itemId}-${variantId} input`);
    if (noteInput && v.note) noteInput.value = v.note;

    const tray = document.getElementById(`note-${itemId}-${variantId}`);
    if (tray && v.addons && v.addons.size > 0) {
      tray.style.display = 'block';
      v.addons.forEach((qty, addonName) => {
        const addonEl = document.getElementById(`addon-qty-${itemId}-${variantId}-${addonName}`);
        if (addonEl) {
          addonEl.textContent = qty;
          addonEl.className = 'qty-display' + (qty === 0 ? ' zero' : '');
        }
      });
    }
  });

  if (expandedItemId) {
    const el = document.getElementById('variant-expand-' + expandedItemId);
    const icon = document.getElementById('expand-icon-' + expandedItemId);
    if (el) el.style.display = 'block';
    if (icon) icon.className = 'ph ph-caret-up';
  }
});
