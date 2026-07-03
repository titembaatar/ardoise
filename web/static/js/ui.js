function toggleHidden(el) {
  el.classList.toggle('hidden');
}

function setActive(btn, selector) {
  document.querySelectorAll(selector).forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
}

function apiLink(method, url, onSuccess) {
  fetch(url, { method }).then(r => { if (r.ok) onSuccess(); });
}

function showToast(msg, type = 'success') {
  const icons = {
    success: 'ph-check-square',
    info:    'ph-info',
    warn:    'ph-warning',
    danger:  'ph-warning-octagon',
  };
  const t = document.createElement('div');
  t.className = 'toast hidden' + (type !== '' ? ' toast--' + type : '');
  t.innerHTML = `<i class="ph ${icons[type]}"></i>${msg}`;
  document.body.appendChild(t);
  requestAnimationFrame(() => toggleHidden(t));
  setTimeout(() => {
    toggleHidden(t);
    setTimeout(() => t.remove(), 500);
  }, 2500);
}

document.addEventListener('DOMContentLoaded', () => {
  const msg = sessionStorage.getItem('toast');
  if (msg) {
    const type = sessionStorage.getItem('toast-type') || 'success';
    sessionStorage.removeItem('toast');
    sessionStorage.removeItem('toast-type');
    showToast(msg, type);
  }
});
