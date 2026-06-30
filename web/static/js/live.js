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
  const indicator = document.getElementById('connectivity-indicator');
  if (!indicator) return;

  const title       = document.getElementById('topbar-title');
  const lightning    = document.getElementById('connectivity-icon');
  const pill         = document.getElementById('connectivity-pill');
  const pillIcon      = pill.querySelector('i');
  const pillText      = pill.querySelector('span');

  const OFFLINE_DEBOUNCE_MS = 3000;
  let offlineTimer = null;
  let isOnline = true;

  function setOnline() {
    if (offlineTimer) {
      clearTimeout(offlineTimer);
      offlineTimer = null;
    }
    isOnline = true;
    render();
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

  async function render() {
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

    const showIndicator = !isOnline || pending > 0 || failed > 0;
    indicator.classList.toggle('hidden', !showIndicator);
    title.classList.toggle('hidden', showIndicator);
  }

  async function flashSuccess(count) {
    pill.classList.remove('hidden');
    pill.className = 'pill pill--tall pill--success';
    pillIcon.className = 'ph ph-thumbs-up';
    pillText.textContent = count;
    indicator.classList.remove('hidden');
    title.classList.add('hidden');

    setTimeout(render, 3000);
  }

  window.connectivityIndicator = { flashSuccess };

  window.addEventListener('offline-queue-changed', render);
  indicator.addEventListener('click', (e) => {
    e.preventDefault();
  });

  render();
}
