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

function updateQty(itemId, variantId, name, price, delta) {
  const key = basketKey(itemId, variantId);
  const existing = basket.get(key);
  const currentQty = existing ? existing.qty : 0;
  const newQty = Math.max(0, currentQty + delta);
  const note = existing ? existing.note : (notes.get(key) || '');

  if (newQty === 0) {
    basket.delete(key);
  } else {
    basket.set(key, { itemId, variantId, name, price, qty: newQty, note });
  }

  const qtyEl = document.getElementById(`qty-${itemId}-${variantId ?? 0}`);
  if (qtyEl) {
    qtyEl.textContent = newQty;
    qtyEl.className = 'qty-display' + (newQty === 0 ? ' zero' : '');
  }

  updateBasketBar();
}

function updateBasketBar() {
  const items = Array.from(basket.values());
  const totalQty = items.reduce((s, i) => s + i.qty, 0);
  const totalCents = items.reduce((s, i) => s + i.price * i.qty, 0);

  const bar = document.getElementById('basket-bar');
  if (!bar) return;  // add this guard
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

async function submitRound(tabId) {
  const waiterId = parseInt(document.getElementById('waiter-select').value);
  const items = Array.from(basket.values()).map(v => ({
    item_id: v.itemId,
    variant_id: v.variantId,
    quantity: v.qty,
    note: v.note || null,
  }));

  const btn = document.getElementById('btn-send');
  btn.disabled = true;
  btn.textContent = '…';

  try {
    const res = await fetch('/api/tabs/' + tabId + '/rounds', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ waiter_id: waiterId, items }),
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
  const noteDiv = document.getElementById(`note-${itemId}-${variantId ?? 0}`);
  if (!noteDiv) return;

  document.querySelectorAll('.note-expand').forEach(el => {
    if (el.id !== `note-${itemId}-${variantId ?? 0}`) {
      el.style.display = 'none';
    }
  });

  const isOpen = noteDiv.style.display !== 'none';
  noteDiv.style.display = isOpen ? 'none' : 'block';
  if (!isOpen) {
    const input = noteDiv.querySelector('input');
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

function getNoteForKey(key) {
    const entry = basket.get(key);
    if (entry) return entry.note || '';
    return notes.get(key) || '';
}

document.addEventListener('htmx:afterSwap', () => {
  basket.forEach((v, key) => {
    const el = document.getElementById(`qty-${v.itemId}-${v.variantId ?? 0}`);
    if (el) {
      el.textContent = v.qty;
      el.className = 'qty-display' + (v.qty === 0 ? ' zero' : '');
    }
    const [itemId, variantId] = key.split(':');
    const input = document.querySelector(`#note-${itemId}-${variantId} input`);
    if (input && v.note) {
      input.value = v.note;
    }
  });
  if (expandedItemId) {
    const el = document.getElementById('variant-expand-' + expandedItemId);
    const icon = document.getElementById('expand-icon-' + expandedItemId);
    if (el) el.style.display = 'block';
    if (icon) icon.className = 'ph ph-caret-up';
  }
});
