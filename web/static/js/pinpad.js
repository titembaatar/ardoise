document.querySelectorAll('[data-pinpad]').forEach(form => {
  const valueInput = form.querySelector('[data-pin-value]');
  const dots       = form.querySelectorAll('[data-pin-dots] .pin-dot');
  let pin = '';

  function render() {
    dots.forEach((dot, i) => dot.classList.toggle('filled', i < pin.length));
    valueInput.value = pin;
  }

  form.querySelectorAll('[data-pin-digit]').forEach(btn => {
    btn.addEventListener('click', () => {
      if (pin.length >= 4) return;
      pin += btn.dataset.pinDigit;
      render();
      if (pin.length === 4) form.requestSubmit();
    });
  });

  const backspace = form.querySelector('[data-pin-backspace]');
  if (backspace) {
    backspace.addEventListener('click', () => {
      pin = pin.slice(0, -1);
      render();
    });
  }
});
