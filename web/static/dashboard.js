const panel = document.querySelector('#private-panel');
const initialLoading = document.querySelector('#dashboard-loading');
const search = document.querySelector('#record-search');
const zone = document.querySelector('#zone');
const rows = document.querySelector('#records');
const status = document.querySelector('#records-status');
const retry = document.querySelector('#retry');
const logout = document.querySelector('#logout');
const logoutError = document.querySelector('#logout-error');
const metrics = {
  'public-ip': 'public_ip',
  'last-check': 'last_check_at',
  watched: 'watched_count',
  synced: 'synced_count',
  pending: 'pending_count',
};
const unknown = 'Sin datos';
let records = [];
let request;

function showStatus(message) {
  status.textContent = message;
  status.hidden = !message;
}

function renderRows() {
  const query = search.value.trim().toLocaleLowerCase('es');
  const matches = records.filter((row) =>
    (!zone.value || row.zone === zone.value) &&
    [row.name, row.zone, row.content].some((value) =>
      (value ?? '').toLocaleLowerCase('es').includes(query)));
  rows.replaceChildren();
  for (const row of matches) {
    const tr = rows.insertRow();
    tr.className = 'border-b border-[#1d2a3f]';
    const values = [
      row.watched == null ? null : row.watched ? 'Sí' : 'No',
      row.name, row.type, row.content,
      row.proxied == null ? null : row.proxied ? 'Sí' : 'No',
      row.ttl, row.status,
    ];
    values.forEach((value, index) => {
      const td = tr.insertCell();
      td.textContent = value ?? unknown;
      td.className = 'wrap-anywhere p-3';
      if (index === 2 || index === 3) td.classList.add('font-mono');
    });
  }
  showStatus(matches.length ? '' : records.length
    ? 'Ningún registro coincide con el filtro.' : 'No hay registros DNS disponibles.');
}

async function load() {
  request?.abort();
  const controller = new AbortController();
  request = controller;
  records = [];
  rows.replaceChildren();
  search.value = '';
  zone.replaceChildren(new Option('Todas las zonas', ''));
  zone.disabled = search.disabled = true;
  retry.hidden = true;
  for (const id of Object.keys(metrics)) document.getElementById(id).textContent = unknown;
  initialLoading.hidden = !panel.hidden;
  showStatus(panel.hidden ? '' : 'Cargando registros DNS…');
  try {
    const response = await fetch('/api/dashboard', {cache: 'no-store', signal: controller.signal});
    if (response.status === 401) {
      panel.hidden = true;
      window.location.replace('/login?reason=session');
      return;
    }
    if (!response.ok) throw new Error('dashboard');
    const data = await response.json();
    if (controller.signal.aborted) return;
    records = data.records;
    for (const [id, key] of Object.entries(metrics)) {
      document.getElementById(id).textContent = data[key] ?? unknown;
    }
    for (const name of [...new Set(records.map((row) => row.zone))].filter(Boolean).sort()) {
      zone.add(new Option(name, name));
    }
    search.disabled = records.length === 0;
    zone.disabled = zone.options.length === 1;
    renderRows();
  } catch {
    if (controller.signal.aborted) return;
    showStatus('No se pudieron consultar los registros DNS.');
    retry.hidden = false;
  }
  initialLoading.hidden = true;
  panel.hidden = false;
}

search.addEventListener('input', renderRows);
zone.addEventListener('change', renderRows);
retry.addEventListener('click', load);
logout.addEventListener('click', async () => {
  logout.disabled = true;
  logoutError.hidden = true;
  try {
    const response = await fetch('/api/logout', {
      method: 'POST', headers: {'Content-Type': 'application/json'}, body: '{}',
    });
    if (!response.ok) throw new Error('logout');
    panel.hidden = true;
    window.location.replace('/login');
  } catch {
    logoutError.textContent = 'No se pudo cerrar sesión. Inténtalo de nuevo.';
    logoutError.hidden = false;
    logout.disabled = false;
  }
});
window.addEventListener('pagehide', () => {
  request?.abort();
  initialLoading.hidden = true;
  panel.hidden = true;
});
window.addEventListener('pageshow', (event) => {
  if (event.persisted) load();
});
load();
