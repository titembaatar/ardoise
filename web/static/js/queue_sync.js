let isSyncing = false;

async function syncQueue() {
  if (isSyncing) return;
  isSyncing = true;

  try {
    const actions = await window.offlineQueue.getAllActions();
    const pending = actions.filter((a) => a.status === 'pending');
    if (!pending.length) return;

    let successCount = 0;

    for (const action of pending) {
      await window.offlineQueue.updateActionStatus(action.id, 'syncing');

      try {
        const { url, body } = buildRequest(action);
        const res = await fetch(url, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body,
        });

        if (res.ok) {
          const data = await res.json();
          successCount++;
          if (successCount === 1 && window.connectivityIndicator) {
            window.connectivityIndicator.flashSuccess(pending.length);
          }

          await window.offlineQueue.removeAction(action.id);
          await onSyncSuccess(action, data);
        } else {
          const reason = `Erreur serveur ${res.status}`;
          await window.offlineQueue.updateActionStatus(action.id, 'failed', reason);
        }
      } catch {
        await window.offlineQueue.updateActionStatus(action.id, 'pending');
        break;
      }
    }

  } finally {
    isSyncing = false;
  }
}

function buildRequest(action) {
  if (action.type === 'create_tab_round') {
    return {
      url: '/api/rounds',
      body: JSON.stringify({
        tab_name:  action.payload.tab_name,
        waiter_id: action.payload.waiter_id,
        items:     action.payload.items,
        client_id: action.id,
      }),
    };
  }

  if (action.type === 'create_round') {
    return {
      url: `/api/tabs/${action.payload.tabId}/rounds`,
      body: JSON.stringify({
        waiter_id: action.payload.waiter_id,
        items:     action.payload.items,
        client_id: action.id,
      }),
    };
  }

  throw new Error(`Unknown action type: ${action.type}`);
}

async function onSyncSuccess(action, data) {
  if (navigator.serviceWorker && navigator.serviceWorker.controller) {
    navigator.serviceWorker.controller.postMessage({
      type: 'tabs-changed',
      tabId: data.Id || data.id,
    });
  }

  if (action.type === 'create_tab_round') {
    const realId  = data.Id || data.id;
    const tempPath = `/tabs/${action.id}`;
    if (window.location.pathname === tempPath && realId) {
      history.replaceState(null, '', `/tabs/${realId}`);
      if (typeof htmx !== 'undefined') {
        htmx.ajax('GET', `/fragments/tabs/${realId}`, {
          target: '#tab-content',
          swap: 'innerHTML',
        });
      }
    }
  }
}

document.addEventListener('ardoise:sse-open', syncQueue);
