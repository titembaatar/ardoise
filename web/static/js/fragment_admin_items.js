function filterSubCategoryOptions(categoryId) {
  const select = document.getElementById('admin-sub-cat-select');
  if (!select) return;
  select.querySelectorAll('option[data-cat]').forEach(opt => {
    opt.hidden = opt.dataset.cat !== String(categoryId);
  });
  select.value = '';
}

function refreshAdminItems() {
  const activeSubCat = document.querySelector('#admin-subcat-bar .btn.active');
  const activeCat    = document.querySelector('#admin-cat-bar .btn.active');
  if (activeSubCat) activeSubCat.click();
  else if (activeCat) activeCat.click();
}

let _pendingCatRestore    = null;
let _pendingSubCatRestore = null;

document.addEventListener('htmx:afterRequest', e => {
  const form = e.detail.elt;
  if (form.tagName !== 'FORM' || !e.detail.successful) return;
  if (!form.action.endsWith('/api/items')) return;
  _pendingCatRestore    = document.getElementById('admin-cat-select')?.value ?? '';
  _pendingSubCatRestore = document.getElementById('admin-sub-cat-select')?.value ?? '';
  form.reset();
  refreshAdminItems();
});

document.addEventListener('htmx:afterSwap', e => {
  if (e.detail.target.id !== 'admin-items-section') return;
  if (_pendingCatRestore === null) return;
  const catSelect = document.getElementById('admin-cat-select');
  if (catSelect && _pendingCatRestore) {
    catSelect.value = _pendingCatRestore;
    filterSubCategoryOptions(_pendingCatRestore);
    const subCatSelect = document.getElementById('admin-sub-cat-select');
    if (subCatSelect && _pendingSubCatRestore) subCatSelect.value = _pendingSubCatRestore;
  }
  _pendingCatRestore    = null;
  _pendingSubCatRestore = null;
});
