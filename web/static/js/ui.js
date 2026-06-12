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

function showToast(msg) {
  const t = document.createElement('div');
  t.className = 'toast hidden';
  t.textContent = msg;
  document.body.appendChild(t);
  requestAnimationFrame(() => toggleHidden(t));
  setTimeout(() => {
    toggleHidden(t);
    setTimeout(() => t.remove(), 300);
  }, 1400);
}

document.addEventListener('DOMContentLoaded', () => {
  const msg = sessionStorage.getItem('toast');
  if (msg) {
    sessionStorage.removeItem('toast');
    showToast(msg);
  }
});
