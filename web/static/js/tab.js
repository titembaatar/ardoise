function toggleRoundEdit(roundId) {
  const card = document.getElementById(`round-${roundId}`);
  if (!card) return;
  card.classList.contains('is-editing')
    ? cancelRoundEdit(roundId)
    : card.classList.add('is-editing');
}

function stepItem(itemId, delta) {
  const row = document.getElementById(`item-${itemId}`);
  if (!row) return;
  const qty = Math.max(0, parseInt(row.dataset.qty, 10) + delta);
  row.dataset.qty = qty;
  row.querySelector('.item-stepper-qty').textContent = qty;
  updateConfirmLabel(row.closest('.round-card'));
}

function cancelRoundEdit(roundId) {
  const card = document.getElementById(`round-${roundId}`);
  if (!card) return;
  card.querySelectorAll('[id^="item-"]').forEach(row => {
    row.dataset.qty = row.dataset.originalQty;
    row.querySelector('.item-stepper-qty').textContent = row.dataset.qty;
  });
  card.classList.remove('is-editing');
  updateConfirmLabel(card);
}

async function confirmRoundEdit(roundId, tabId) {
  const card = document.getElementById(`round-${roundId}`);
  if (!card) return;

  const changed = [...card.querySelectorAll('[id^="item-"]')]
    .filter(row => row.dataset.qty !== row.dataset.originalQty);

  if (changed.length === 0) {
    card.classList.remove('is-editing');
    return;
  }

  const confirmBtn = card.querySelector('[data-role="confirm"]');
  if (confirmBtn) { confirmBtn.disabled = true; confirmBtn.textContent = '…'; }

  for (const row of changed) {
    const itemId = row.id.replace('item-', '');
    const qty    = parseInt(row.dataset.qty, 10);
    const url    = `/api/tabs/${tabId}/rounds/${roundId}/items/${itemId}`;
    try {
      if (qty === 0) {
        await fetch(url, { method: 'DELETE' });
      } else {
        await fetch(url, {
          method:  'PATCH',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body:    new URLSearchParams({ quantity: qty }),
        });
      }
    } catch {
      // continue with remaining items
    }
  }

  window.location.reload();
}

function updateConfirmLabel(card) {
  if (!card) return;
  const btn = card.querySelector('[data-role="confirm"]');
  if (!btn) return;
  const changed = [...card.querySelectorAll('[id^="item-"]')]
    .filter(row => row.dataset.qty !== row.dataset.originalQty).length;
  btn.textContent = changed > 0 ? `Confirmer (${changed})` : 'Confirmer';
}
