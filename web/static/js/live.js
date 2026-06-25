if (document.getElementById('tabs-list')) {
  const es = new EventSource('/events/tabs');
  es.onmessage = () => {
    htmx.ajax('GET', '/fragments/tabs', { target: '#tabs-list', swap: 'innerHTML' });
  };
  es.onerror = () => {};
}
