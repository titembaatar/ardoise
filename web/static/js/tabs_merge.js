function formatCents(cents) {
  if (cents == null || cents === 0) return '- €';
  return (cents / 100).toFixed(2) + ' €';
}

function pendingPill(isPending) {
  return `<span class="pill ${isPending ? 'pill--warning' : 'pill--danger'}">
    ${isPending ? 'En attente' : 'Échec'}
  </span>`;
}

function roundTotal(items) {
  return (items || []).reduce((s, i) => s + (i.price != null ? i.price * i.quantity : 0), 0);
}

function roundItemsHtml(items) {
  return (items || []).map((item) => `
    <div class="list__item">
      <span class="list__label">${item.quantity}x</span>
      <span class="list__name">${item.item_name || 'article #' + item.item_id}</span>
      <span class="list__value">${item.price != null ? formatCents(item.price * item.quantity) : '- €'}</span>
    </div>
  `).join('');
}

function roundCardHtml(action) {
  const isPending = action.status === 'pending' || action.status === 'syncing';
  const items     = action.payload.items || [];
  const total     = roundTotal(items);
  return `
    <div class="flex items-center gap-4 text-mono text-dim text-sm uppercase">
      ${pendingPill(isPending)}
    </div>
    <div class="list list--slim">
      ${roundItemsHtml(items)}
    </div>
    <div class="mb-4 bt-1">
      <div class="flex items-end text-mono text-base text-accent slim">
        <div class="flex-1"></div>
        <span>${formatCents(total)}</span>
      </div>
    </div>
  `;
}

async function mergeOfflineTabs() {
  const list = document.getElementById('tabs-list');
  if (!list) return;

  list.querySelectorAll('[data-offline-tab]').forEach((el) => el.remove());
  list.querySelectorAll('[data-offline-round]').forEach((el) => el.remove());

  const actions = await window.offlineQueue.getAllActions();
  if (!actions.length) return;

  const pendingTabs = actions.filter((a) =>
    a.type === 'create_tab_round' && a.status !== 'failed'
  );

  let container = list.querySelector('.flex.flex-col');
  if (pendingTabs.length && !container) {
    list.innerHTML = '<div class="flex flex-col gap-2"></div>';
    container = list.querySelector('.flex.flex-col');
  }

  pendingTabs.forEach((action) => {
    const name      = action.payload.tab_name || 'Ardoise en attente';
    const isPending = action.status === 'pending' || action.status === 'syncing';
    const total     = roundTotal(action.payload.items);

    const card = document.createElement('a');
    card.className = 'card flex justify-between items-center';
    card.href = `/tabs/${action.id}`;
    card.dataset.offlineTab = action.id;
    card.innerHTML = `
      <div>
        <div class="card__name">${name}</div>
        <div class="card__meta">${pendingPill(isPending)}</div>
      </div>
      <div class="card__total">${formatCents(total)}</div>
    `;
    if (container) container.prepend(card);
  });

  const pendingRounds = actions.filter((a) =>
    a.type === 'create_round' && a.status !== 'failed'
  );

  pendingRounds.forEach((action) => {
    const tabId   = action.payload.tabId;
    const tabCard = list.querySelector(`a[href="/tabs/${tabId}"]`);
    if (!tabCard) return;

    const isPending = action.status === 'pending' || action.status === 'syncing';
    const meta = tabCard.querySelector('.card__meta');
    if (meta) {
      const pill = document.createElement('span');
      pill.className = `pill ${isPending ? 'pill--warning' : 'pill--danger'}`;
      pill.dataset.offlineRound = action.id;
      pill.textContent = isPending ? 'En attente' : 'Echec';
      meta.replaceWith(pill);
    }

    const totalEl = tabCard.querySelector('.card__total');
    if (totalEl) {
      const pendingAmount = roundTotal(action.payload.items);
      const currentText  = totalEl.textContent.replace(/^~\s*/, '').trim();
      const currentCents = Math.round(parseFloat(currentText) * 100) || 0;
      totalEl.textContent = '~ ' + formatCents(currentCents + pendingAmount);
    }
  });
}

async function mergeOfflineRounds() {
  const tabContent = document.getElementById('tab-content');
  if (!tabContent) return;

  tabContent.querySelectorAll('[data-offline-round-card]').forEach((el) => el.remove());
  tabContent.querySelectorAll('[data-offline-tab-detail]').forEach((el) => el.remove());

  const actions = await window.offlineQueue.getAllActions();

  const tabId = tabContent.dataset.tabId;
  if (tabId && !tabId.startsWith('temp-')) {
    const pendingRounds = actions.filter((a) =>
      a.type === 'create_round' &&
      String(a.payload.tabId) === String(tabId) &&
      a.status !== 'failed'
    );

    const closeBtn = tabContent.querySelector('[commandfor="modal-close-tab"]')
      || tabContent.querySelector('.fab')
      || null;

    pendingRounds.forEach((action) => {
      const card = document.createElement('div');
      card.className = 'card round-card flex flex-col overflow-hidden mb-4';
      card.dataset.offlineRoundCard = action.id;
      card.innerHTML = roundCardHtml(action);
      if (closeBtn) tabContent.insertBefore(card, closeBtn);
      else tabContent.appendChild(card);
    });

    if (pendingRounds.length > 0) {
      const pendingTotal = pendingRounds.reduce((s, a) => s + roundTotal(a.payload.items), 0);
      const headerTotal  = tabContent.querySelector('#tab-header .card__total');
      if (headerTotal) {
        const currentText  = headerTotal.textContent.replace(/^~\s*/, '').trim();
        const currentCents = Math.round(parseFloat(currentText) * 100) || 0;
        headerTotal.textContent = '~ ' + formatCents(currentCents + pendingTotal);
      }
    }
  }

  const currentPath = window.location.pathname;
  const tempMatch   = currentPath.match(/^\/tabs\/(temp-[^/]+)$/);
  if (!tempMatch) return;

  const tempId = tempMatch[1];
  const action = actions.find((a) =>
    a.type === 'create_tab_round' && a.id === tempId && a.status !== 'failed'
  );
  if (!action) return;

  tabContent.innerHTML = '';

  const name      = action.payload.tab_name || 'Ardoise en attente';
  const isPending = action.status === 'pending' || action.status === 'syncing';
  const total     = roundTotal(action.payload.items);

  const detail = document.createElement('div');
  detail.dataset.offlineTabDetail = tempId;
  detail.innerHTML = `
    <div class="card flex flex-col mb-4">
      <div class="flex items-center justify-between w-full">
        <div>
          <div class="flex items-center flex-1">
            <span class="card__title">${name}</span>
          </div>
          <div class="card__meta">${pendingPill(isPending)}</div>
        </div>
        <div class="card__total">${formatCents(total)}</div>
      </div>
    </div>
    <div class="card round-card flex flex-col overflow-hidden mb-4">
      ${roundCardHtml(action)}
    </div>
    <a class="btn fab" href="javascript:void(0)"
       onclick="showToast('En attente de synchronisation', 'warn')">
      <i class="ph ph-plus"></i> Tournée
    </a>
  `;
  tabContent.prepend(detail);
}

mergeOfflineTabs();
mergeOfflineRounds();

window.addEventListener('offline-queue-changed', () => {
  mergeOfflineTabs();
  mergeOfflineRounds();
});
