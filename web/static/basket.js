const basket = {};

function setActiveCategory(btn) {
	document.querySelectorAll('.cat-btn').forEach(b => b.classList.remove('active'));
	btn.classList.add('active');
}

function setActiveSubCategory(btn) {
	document.querySelectorAll('#subcat-bar .cat-btn').forEach(b => b.classList.remove('active'));
	btn.classList.add('active');
}

function updateQty(itemId, itemName, itemPrice, delta) {
	if (!basket[itemId]) {
		basket[itemId] = { name: itemName, price: itemPrice, qty: 0 };
	}

	basket[itemId].qty = Math.max(0, basket[itemId].qty + delta);
	if (basket[itemId].qty === 0) delete basket[itemId];

	const qtyEl = document.getElementById('qty-' + itemId);
	const qty = basket[itemId]?.qty ?? 0;
	if (qtyEl) {
		qtyEl.textContent = qty;
		qtyEl.className = 'qty-display' + (qty === 0 ? ' zero' : '');
	}

	updateBasketBar();
}

function updateBasketBar() {
	const items = Object.values(basket);
	const totalQty = items.reduce((s, i) => s + i.qty, 0);
	const totalCents = items.reduce((s, i) => s + i.price * i.qty, 0);

	const bar = document.getElementById('basket-bar');
	const countEl = document.getElementById('basket-count');
	const totalEl = document.getElementById('basket-total');
	const sendBtn = document.getElementById('btn-send');

	if (totalQty === 0) {
		bar.classList.remove('visible');
		sendBtn.disabled = true;
	} else {
		bar.classList.add('visible');
		sendBtn.disabled = false;
		countEl.textContent = totalQty + (totalQty > 1 ? ' articles' : ' article');
		totalEl.textContent = formatCents(totalCents);
	}
}

function formatCents(cents) {
	return (cents / 100).toFixed(2) + ' €';
}

async function submitRound() {
	const tabId = document.getElementById('round-data').dataset.tabId;
	const waiterId = parseInt(document.getElementById('waiter-select').value);
	const items = Object.entries(basket).map(([id, v]) => ({
		item_id: parseInt(id),
		quantity: v.qty,
	}));

	const btn = document.getElementById('btn-send');
	btn.disabled = true;
	btn.textContent = '…';
	try {
		const res = await fetch('/api/tabs/' + tabId + '/rounds', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ waiter_id: waiterId, items }),
		});

		if (res.ok) {
			sessionStorage.setItem('toast', 'Tournée envoyée ✓');
			window.location.href = '/';
		} else {
			alert('Erreur lors de l\'envoi. Réessayez.');
			btn.disabled = false;
			btn.textContent = 'Envoyer ↑';
		}
	} catch(e) {
		alert('Erreur réseau.');
		btn.disabled = false;
		btn.textContent = 'Envoyer ↑';
	}
}

document.addEventListener('htmx:afterSwap', () => {
	Object.entries(basket).forEach(([id, v]) => {
		const el = document.getElementById('qty-' + id);
		if (el) {
			el.textContent = v.qty;
			el.className = 'qty-display' + (v.qty === 0 ? ' zero' : '');
		}
	});
});
