const DB_NAME = 'ardoise-offline';
const DB_VERSION = 1;
const STORE_NAME = 'queue';

function openQueueDB() {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, DB_VERSION);
    request.onupgradeneeded = () => {
      const db = request.result;
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        const store = db.createObjectStore(STORE_NAME, { keyPath: 'id' });
        store.createIndex('status', 'status');
        store.createIndex('createdAt', 'createdAt');
      }
    };

    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

function generateId() {
  return 'temp-' + crypto.randomUUID();
}

async function enqueueAction(type, payload) {
  const db = await openQueueDB();
  const action = {
    id: generateId(),
    type,
    status: 'pending',
    failureReason: null,
    createdAt: Date.now(),
    payload,
  };

  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite');
    tx.objectStore(STORE_NAME).add(action);
    tx.oncomplete = () => {
      resolve(action);
      window.dispatchEvent(new CustomEvent('offline-queue-changed'));
    };
    tx.onerror = () => reject(tx.error);
  });
}

async function getAllActions() {
  const db = await openQueueDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readonly');
    const request = tx.objectStore(STORE_NAME).index('createdAt').getAll();
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

async function getActionsByStatus(status) {
  const db = await openQueueDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readonly');
    const request = tx.objectStore(STORE_NAME).index('status').getAll(status);
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

async function updateActionStatus(id, status, failureReason = null) {
  const db = await openQueueDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite');
    const store = tx.objectStore(STORE_NAME);
    const getRequest = store.get(id);

    getRequest.onsuccess = () => {
      const action = getRequest.result;
      if (!action) return;
      action.status = status;
      action.failureReason = failureReason;
      store.put(action);
    };

    tx.oncomplete = () => {
      resolve();
      window.dispatchEvent(new CustomEvent('offline-queue-changed'));
    };
    tx.onerror = () => reject(tx.error);
  });
}

async function removeAction(id) {
  const db = await openQueueDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite');
    tx.objectStore(STORE_NAME).delete(id);
    tx.oncomplete = () => {
      resolve();
      window.dispatchEvent(new CustomEvent('offline-queue-changed'));
    };
    tx.onerror = () => reject(tx.error);
  });
}

window.offlineQueue = {
  enqueueAction,
  getAllActions,
  getActionsByStatus,
  updateActionStatus,
  removeAction,
};
