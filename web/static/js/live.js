(function () {
  const tabsList   = document.getElementById('tabs-list');
  const tabContent = document.getElementById('tab-content');

  if (tabsList || tabContent) {
    const es = new EventSource('/events/tabs');

    es.onmessage = (e) => {
      if (tabsList) {
        htmx.ajax('GET', '/fragments/tabs', { target: '#tabs-list', swap: 'innerHTML' });
      }

      if (tabContent && e.data === tabContent.dataset.tabId) {
        if (isTabPageBusy()) return; // don't clobber an open edit/dialog
        htmx.ajax('GET', `/fragments/tabs/${tabContent.dataset.tabId}`,
          { target: '#tab-content', swap: 'innerHTML' });
      }

      if (navigator.serviceWorker && navigator.serviceWorker.controller) {
        navigator.serviceWorker.controller.postMessage({ type: 'tabs-changed', tabId: e.data });
      }
    };

    es.onopen = () => document.dispatchEvent(new CustomEvent('ardoise:sse-open'));

    es.onerror = () => document.dispatchEvent(new CustomEvent('ardoise:sse-error'));
  }

  initConnectivityIndicator();
})();

function isTabPageBusy() {
  const renameForm = document.getElementById('tab-header-edit');
  if (renameForm && !renameForm.classList.contains('hidden')) return true;

  if (document.querySelector('.round-card.is-editing')) return true;

  const closeDialog = document.getElementById('modal-close-tab');
  if (closeDialog && closeDialog.open) return true;

  return false;
}

function initConnectivityIndicator() {
  const lightning = document.getElementById('connectivity-icon');
  if (!lightning) return;

  const title    = document.getElementById('topbar-title');
  const pill     = document.getElementById('connectivity-pill');
  const pillIcon = pill.querySelector('i');
  const pillText = pill.querySelector('span');

  const OFFLINE_DEBOUNCE_MS = 3000;
  let offlineTimer = null;
  let isOnline = true;

  function setOnline() {
    if (offlineTimer) {
      clearTimeout(offlineTimer);
      offlineTimer = null;
    }
    isOnline = true;
    setTimeout(render, 3500);
  }

  function setOfflineDebounced() {
    if (offlineTimer) return;
    offlineTimer = setTimeout(() => {
      offlineTimer = null;
      isOnline = false;
      render();
    }, OFFLINE_DEBOUNCE_MS);
  }

  const tabsList   = document.getElementById('tabs-list');
  const tabContent = document.getElementById('tab-content');
  if (tabsList || tabContent) {
    document.addEventListener('ardoise:sse-open', setOnline);
    document.addEventListener('ardoise:sse-error', setOfflineDebounced);
  } else {
    window.addEventListener('online', setOnline);
    window.addEventListener('offline', setOfflineDebounced);
  }

  async function getCounts() {
    const all = await window.offlineQueue.getAllActions();
    const pending = all.filter((a) => a.status === 'pending' || a.status === 'syncing').length;
    const failed = all.filter((a) => a.status === 'failed').length;
    return { pending, failed };
  }

  let isFlashing = false;

  async function render() {
    if (isFlashing) return;
    const { pending, failed } = await getCounts();

    lightning.className = 'ph ' + (isOnline ? 'ph-lightning text-success' : 'ph-lightning-slash text-danger');

    if (failed > 0) {
      pill.classList.remove('hidden');
      pill.className = 'pill pill--tall';
      pillIcon.className = 'ph ph-x';
      pillText.textContent = failed;
    } else if (pending > 0) {
      pill.classList.remove('hidden');
      pill.className = 'pill pill--tall pill--info';
      pillIcon.className = 'ph ph-circle-notch spin';
      pillText.textContent = pending;
    } else {
      pill.classList.add('hidden');
    }
    if (failed > 0) pill.classList.add('pill--danger');

    const showPill = !isOnline || pending > 0 || failed > 0;
    title.classList.toggle('hidden', showPill);
  }

  async function flashSuccess(count) {
    isFlashing = true;
    pill.classList.remove('hidden');
    pill.className = 'pill pill--tall pill--success';
    pillIcon.className = 'ph ph-thumbs-up';
    pillText.textContent = count;
    title.classList.add('hidden');

    setTimeout(() => {
      isFlashing = false;
      render();
    }, 3000);
  }

  window.connectivityIndicator = { flashSuccess };

  window.addEventListener('offline-queue-changed', () => { if (!isFlashing) render(); });
  document.getElementById('connectivity-pill').addEventListener('click', (e) => {
    e.preventDefault();
    openQueueModal();
  });

  render();
}

async function openQueueModal() {
  const modal = document.getElementById('modal-queue');
  const list  = document.getElementById('modal-queue-list');
  if (!modal || !list) return;

  await renderQueueList(list);
  modal.showModal();

  const refresh = () => { if (modal.open) renderQueueList(list); };
  window.addEventListener('offline-queue-changed', refresh);
  modal.addEventListener('close', () => {
    window.removeEventListener('offline-queue-changed', refresh);
  }, { once: true });
}

async function renderQueueList(list) {
  const actions = await window.offlineQueue.getAllActions();
  list.innerHTML = '';

  if (!actions.length) {
    list.innerHTML = `
      <div class="empty">
        <div class="empty__icon">
          <i class="ph ph-scroll"></i>
        </div>
        File vide
      </div>`;
    return;
  }

  actions.forEach((action) => {
    const isPending = action.status === 'pending' || action.status === 'syncing';
    const isFailed  = action.status === 'failed';
    const items     = action.payload.items || [];
    const tabName   = action.payload.tab_name || `Tournée (ardoise #${action.payload.tabId || '?'})`;
    const label     = action.type === 'create_tab_round' ? `${tabName}` : `${tabName}`;

    const itemsHtml = items.map((item) => `
      <div class="list__item">
        <span class="list__label">${item.quantity}x</span>
        <span class="list__name">${item.item_name || 'article #' + item.item_id}</span>
      </div>
    `).join('');

    const el = document.createElement('div');
    el.className = 'card round-card flex flex-col overflow-hidden';
    el.dataset.queueItem = action.id;
    el.innerHTML = `
      <div class="flex items-center justify-between gap-2 mb-2">
        <span class="card__name truncate">${label}</span>
        <span class="pill ${isPending ? 'pill--warning' : 'pill--danger'} shrink-0">
          ${isPending ? 'En attente' : 'Échec'}
        </span>
      </div>
      <div class="list list--slim">
        ${itemsHtml}
      </div>
      ${isFailed ? `
      <div class="text-sm text-danger bt-1 mt-2 pt-2">${action.failureReason || 'Erreur inconnue'}</div>
      <div class="flex gap-2 mt-2">
        <button class="btn flex-1" onclick="retryQueueAction('${action.id}')">
          <i class="ph ph-arrow-clockwise"></i> Réessayer
        </button>
        <button class="btn btn--danger flex-1" onclick="discardQueueAction('${action.id}')">
          <i class="ph ph-trash"></i> Supprimer
        </button>
      </div>` : ''}
    `;
    list.appendChild(el);
  });
}

async function retryQueueAction(id) {
  await window.offlineQueue.updateActionStatus(id, 'pending');
  document.dispatchEvent(new CustomEvent('ardoise:sse-open'));
}

async function discardQueueAction(id) {
  await window.offlineQueue.removeAction(id);
}
