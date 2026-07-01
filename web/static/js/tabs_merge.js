async function mergeOfflineTabs() {
  const list = document.getElementById('tabs-list');
  if (!list) return;

  list.querySelectorAll('[data-offline-tab]').forEach((el) => el.remove());

  const actions = await window.offlineQueue.getAllActions();
  const pending = actions.filter((a) =>
    a.type === 'create_tab_round' && a.status !== 'failed'
  );
  if (!pending.length) return;

  let container = list.querySelector('.flex.flex-col');
  if (!container) {
    list.innerHTML = '<div class="flex flex-col gap-2"></div>';
    container = list.querySelector('.flex.flex-col');
  }

  pending.forEach((action) => {
    const name      = action.payload.tab_name || 'Ardoise en attente';
    const href      = `/tabs/${action.id}`;
    const isPending = action.status === 'pending' || action.status === 'syncing';

    const card = document.createElement('a');
    card.className = 'card flex justify-between items-center';
    card.href      = href;
    card.dataset.offlineTab = action.id;

    card.innerHTML = `
      <div>
        <div class="card__name">${name}</div>
        <div class="card__meta">
          <span class="pill pill--tall ${isPending ? 'pill--warning' : 'pill--danger'}">
            <i class="ph ${isPending ? 'ph-circle-notch spin' : 'ph-x'}"></i>
            ${isPending ? 'En attente' : 'Échec'}
          </span>
        </div>
      </div>
      <div class="card__total">- €</div>
    `;

    container.prepend(card);
  });
}

mergeOfflineTabs();
window.addEventListener('offline-queue-changed', mergeOfflineTabs);
