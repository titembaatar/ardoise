(function () {
  const tabsList   = document.getElementById('tabs-list');
  const tabContent = document.getElementById('tab-content');
  if (!tabsList && !tabContent) return;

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

  es.onerror = () => {};
})();

function isTabPageBusy() {
  const renameForm = document.getElementById('tab-header-edit');
  if (renameForm && !renameForm.classList.contains('hidden')) return true;

  if (document.querySelector('.round-card.is-editing')) return true;

  const closeDialog = document.getElementById('modal-close-tab');
  if (closeDialog && closeDialog.open) return true;

  return false;
}
