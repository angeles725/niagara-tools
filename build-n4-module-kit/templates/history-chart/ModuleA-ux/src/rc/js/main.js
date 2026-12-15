/*
 * main.js — boot only: wire the store to the page and start polling. The history comes from ?id=/station/history.
 */
(function () {
  var id = new URLSearchParams(location.search).get('id') || '';
  var cfg = Object.assign({}, ModuleAConfig, { id: id });
  var store = ModuleAChartStore.create(ModuleAChartApi, cfg);
  var range = document.querySelector('#range');
  store.subscribe(function (state) { ModuleAChart.render(document, state); });
  range.addEventListener('change', function () { store.setRange(range.value); });
  if (id === '') {
    document.querySelector('#note').textContent = 'add ?id=/station/history to the address';
    return;
  }
  store.start();
}());
