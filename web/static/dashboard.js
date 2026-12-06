const panel = document.getElementById('private-panel');
const initialLoading = document.getElementById('dashboard-loading');
const search = document.getElementById('record-search');
const zone = document.getElementById('zone');
const rows = document.getElementById('records');
const recordsStatus = document.getElementById('records-status');
const retry = document.getElementById('retry');
const pagination = document.getElementById('pagination');
const previous = document.getElementById('prev-page');
const next = document.getElementById('next-page');
const pageStatus = document.getElementById('page-status');
const watchedTargets = document.getElementById('watched-targets');
const targetError = document.getElementById('target-error');

const syncStatus = document.getElementById('sync-status');
const metrics = {
  'public-ip': 'public_ip',
  'last-check': 'last_check_at',
  watched: 'watched_count',
  synced: 'synced_count',
  pending: 'pending_count',
};
const statusMessages = {
  waiting: 'En espera de la próxima comprobación.',
  unchanged: 'Sin cambios. La IP pública coincide con el registro.',
  updated: 'Registro actualizado en Cloudflare.',
  target_required: 'Elige el registro A que quieres mantener actualizado.',
  record_unavailable: 'El registro ya no está disponible. Selecciona un destino válido.',
  zone_out_of_scope: 'La zona ya no está seleccionada en Cloudflare.',
  configuration_unavailable: 'Revisa la configuración de Cloudflare.',
  cloudflare_access_denied: 'Cloudflare rechazó el acceso. Revisa los permisos y el alcance del token.',
  public_ip_unavailable: 'No se pudo obtener una IPv4 pública.',
  rate_limited: 'Cloudflare limitó las solicitudes. Se reintentará más tarde.',
  write_unconfirmed: 'Cloudflare no confirmó la actualización. Se comprobará el valor del registro en el próximo ciclo.',
  temporary: 'No se pudo completar la comprobación.',
};
let zones = [];
let targets = [];
let collectionRevision = 0;
let catalogInitialized = false;
let records = [];
let page = 1;
let totalPages = 0;
let listLoading = false;
let saving = false;
let requestingSync = false;
let leaving = false;
let lastSummaryRequest = 0;
let summaryRequest;
let listRequest;
let searchTimer;
let retryAction;

async function request(path, options) {
  const response = await fetch(path, options);
  if (response.status === 401) {
    leaving = panel.hidden = true;
    window.location.replace('/login?reason=session');
    return;
  }
  const data = await response.json();
  if (!response.ok) throw new Error(data.error?.message);
  return data;
}

function showRecordsStatus(message, action) {
  recordsStatus.textContent = message;
  recordsStatus.hidden = !message;
  retry.hidden = !action;
  retryAction = action;
}

function isTarget(row) {
  return targets.find(t => t.zone_id === row.zone_id && t.record_id === row.id);
}

function renderRows() {
  rows.replaceChildren();
  for (const row of records) {
    const tr = rows.insertRow();
    tr.className = 'border-b border-[#1d2a3f]';
    const current = isTarget(row);
    const blocked = current && ['record_unavailable', 'zone_out_of_scope'].includes(current.reason);
    const action = tr.insertCell();
    action.className = 'p-3';
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'panel-button px-2 text-[#82c5ff]';
    button.textContent = current && !blocked ? 'Vigilado' : 'Vigilar';
    button.setAttribute('aria-label', button.textContent + ' ' + row.name);
    button.disabled = saving || (current && !blocked);
    button.addEventListener('click', () => saveTarget({
      zone_id: row.zone_id, record_id: row.id, expected_name: row.name, target_revision: current?.target_revision,
    }));
    action.append(button);
    const values = [
      row.name, row.type, row.content,
      row.proxied == null ? null : row.proxied ? 'Sí' : 'No',
      row.ttl === 1 ? 'Auto' : row.ttl, current ? statusMessages[current.reason || current.status] : null,
    ];
    values.forEach((value, index) => {
      const cell = tr.insertCell();
      cell.className = 'wrap-anywhere p-3';
      cell.textContent = value ?? '—';
      if (index === 1 || index === 2) cell.classList.add('font-mono');
    });
  }
  pagination.hidden = totalPages <= 1;
  previous.disabled = listLoading || page <= 1;
  next.disabled = listLoading || page >= totalPages;
  pageStatus.textContent = 'Página ' + page + ' de ' + totalPages;
}

async function loadRecords() {
  clearTimeout(searchTimer);
  listRequest?.abort();
  const controller = new AbortController();
  listRequest = controller;
  records = [];
  if (!zone.value) {
    totalPages = 0;
    listLoading = false;
    renderRows();
    showRecordsStatus('Configura Cloudflare para consultar los registros de tus zonas.');
    return;
  }
  listLoading = true;
  renderRows();
  showRecordsStatus('Cargando registros DNS…');
  const params = new URLSearchParams({zone_id: zone.value, page, q: search.value.trim()});
  try {
    const data = await request('/api/dashboard/records?' + params, {signal: controller.signal});
    if (controller.signal.aborted || !data) return;
    records = data.records;
    totalPages = data.total_pages;
    if (page > 1 && page > totalPages) {
      page = Math.max(totalPages, 1);
      return loadRecords();
    }
    showRecordsStatus(records.length ? '' : 'No hay registros A que coincidan.');
  } catch (error) {
    if (controller.signal.aborted) return;
    totalPages = 0;
    showRecordsStatus(error.message || 'No se pudieron consultar los registros DNS.', loadRecords);
  } finally {
    if (!controller.signal.aborted && !leaving) {
      listLoading = false;
      renderRows();
    }
  }
}

function updateTarget() {
  watchedTargets.replaceChildren();
  for (const t of targets) {
    const item = document.createElement('div');
    const text = document.createElement('p');
    text.textContent = t.name + ' · ' + t.zone_name + ' · ' + (statusMessages[t.reason || t.status] || t.status) +
      (t.checked_at ? ' · ' + new Date(t.checked_at).toLocaleString('es') : '') +
      (t.manual ? ' · ' + (t.manual === 'queued' ? 'En cola' : 'Comprobando…') : '');
    item.append(text);
    for (const [label, action, disabled] of [
      ['Quitar', () => mutate('/api/dashboard/targets/remove', t), false],
      ['Sincronizar ahora', () => mutate('/api/dashboard/sync', t), !!t.manual || !!t.reason && t.status !== 'error' || ['record_unavailable','zone_out_of_scope','configuration_unavailable'].includes(t.reason)],
    ]) {
      const button = document.createElement('button'); button.type = 'button';
      button.className = 'panel-button text-[#82c5ff]'; button.textContent = label;
      button.disabled = saving || disabled; button.addEventListener('click', action); item.append(button);
    }
    watchedTargets.append(item);
  }
  if (!targets.length) watchedTargets.textContent = 'Ningún registro vigilado';
  renderRows();
}

async function loadSummary(initial = false) {
  summaryRequest?.abort();
  const controller = new AbortController();
  summaryRequest = controller;
  lastSummaryRequest = Date.now();
  try {
    const data = await request('/api/dashboard', {signal: controller.signal});
    if (controller.signal.aborted || !data) return;
    for (const [id, key] of Object.entries(metrics)) {
      let value = data[key];
      if (key === 'last_check_at' && value) value = new Date(value).toLocaleString('es');
      document.getElementById(id).textContent = value ?? 'Sin datos';
    }
    const recordUpdated = JSON.stringify(targets) !== JSON.stringify(data.targets);
    targets = data.targets || [];
    collectionRevision = data.collection_revision;
    syncStatus.textContent = 'Errores: ' + data.error_count + (data.cycle?.status === 'running' ? ' · Comprobación en curso' : '');
    const updatedZones = data.zones || [];
    const zonesChanged = JSON.stringify(zones) !== JSON.stringify(updatedZones);
    const initializeCatalog = initial || !catalogInitialized;
    if (zonesChanged || initializeCatalog) {
      catalogInitialized = true;
      const selected = zone.value;
      zones = updatedZones;
      zone.replaceChildren(...zones.map(item => new Option(item.name, item.id)));
      if (zones.some(item => item.id === selected)) zone.value = selected;

      if (!zones.length) zone.add(new Option('Sin zonas disponibles', ''));
      zone.disabled = search.disabled = !zones.length;
      page = 1;
      void loadRecords();
    } else if (recordUpdated && records.some(isTarget)) {
      void loadRecords();
    }
    updateTarget();
  } catch {
    if (!controller.signal.aborted) {
      syncStatus.textContent = 'No se pudo consultar el estado de sincronización.';
      if (!catalogInitialized) showRecordsStatus('No se pudieron consultar las zonas guardadas.', () => loadSummary(true));
    }
  } finally {
    if (!controller.signal.aborted && !leaving) {
      initialLoading.hidden = true;
      panel.hidden = false;
      summaryRequest = null;
    }
  }
}

async function mutate(path, selection) {
  if (saving) return;
  saving = true;
  targetError.textContent = '';
  updateTarget();
  try {
    const body = path.endsWith('/add') ? {...selection, collection_revision: collectionRevision} :
      {zone_id: selection.zone_id, record_id: selection.record_id, target_revision: selection.target_revision};
    await request(path, {method: 'POST', headers: {'Content-Type':'application/json'}, body: JSON.stringify(body)});
  } catch (error) {
    targetError.textContent = error.message || 'No se pudo completar la operación.';
  } finally {
    saving = false;
    await loadSummary();
    updateTarget();
  }
}
function saveTarget(selection) { return mutate('/api/dashboard/targets/add', selection); }

search.addEventListener('input', () => {
  clearTimeout(searchTimer);
  listRequest?.abort();
  page = 1;
  totalPages = 0;
  records = [];
  renderRows();
  searchTimer = setTimeout(loadRecords, 250);
});
zone.addEventListener('change', () => { page = 1; loadRecords(); });
previous.addEventListener('click', () => { page--; loadRecords(); });
next.addEventListener('click', () => { page++; loadRecords(); });
retry.addEventListener('click', () => retryAction?.());
window.addEventListener('pagehide', () => {
  leaving = true;
  summaryRequest?.abort();
  listRequest?.abort();
  clearTimeout(searchTimer);
  panel.hidden = true;
});
window.addEventListener('pageshow', event => {
  if (event.persisted) {
    leaving = false;
    loadSummary(true);
  }
});
setInterval(() => {
  if (!leaving && !saving && !requestingSync && !summaryRequest && !document.hidden &&
      (targets.some(t => t.manual) || Date.now() - lastSummaryRequest >= 15000)) loadSummary();
}, 1500);
loadSummary(true);
