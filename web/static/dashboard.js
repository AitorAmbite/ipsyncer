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
const watchedCount = document.getElementById('watched-count');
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

const SVG_NS = 'http://www.w3.org/2000/svg';
const ICONS = {
  sync: 'M20 11a8 8 0 0 0-14.9-3M4 5v3.5h3.5M4 13a8 8 0 0 0 14.9 3M20 19v-3.5h-3.5',
  del: 'M4 7h16M10 11v6m4-6v6M6 7l1 12h10l1-12M9 7V4h6v3',
};

function icon(name, spin) {
  const svg = document.createElementNS(SVG_NS, 'svg');
  for (const [k, v] of Object.entries({viewBox: '0 0 24 24', width: 16, height: 16, fill: 'none', stroke: 'currentColor',
    'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true'})) svg.setAttribute(k, v);
  if (spin) svg.classList.add('animate-spin');
  const path = document.createElementNS(SVG_NS, 'path');
  path.setAttribute('d', ICONS[name]);
  svg.append(path);
  return svg;
}

function targetTone(t) {
  if (t.manual) return 'busy';
  if (t.status === 'error' || ['record_unavailable', 'zone_out_of_scope', 'configuration_unavailable'].includes(t.reason)) return 'error';
  if (t.status === 'unchanged' || t.status === 'updated') return 'ok';
  return 'idle';
}

function targetRow(t) {
  const tone = targetTone(t);
  const row = document.createElement('div');
  row.className = 'target-row';
  const info = document.createElement('div');
  info.className = 'flex min-w-0 gap-3.5';
  const dot = document.createElement('span');
  dot.className = 'target-dot';
  dot.dataset.tone = tone;
  dot.setAttribute('aria-hidden', 'true');
  const body = document.createElement('div');
  body.className = 'min-w-0';
  const title = document.createElement('p');
  title.className = 'flex flex-wrap items-baseline gap-x-2.5 gap-y-1';
  const name = document.createElement('span');
  name.className = 'font-mono text-[15px] font-semibold wrap-anywhere';
  name.textContent = t.name;
  const zoneTag = document.createElement('span');
  zoneTag.className = 'rounded-xs border border-[#26364f] px-2 py-0.5 text-xs text-[#93a4bd]';
  zoneTag.textContent = t.zone_name;
  title.append(name, zoneTag);
  const msg = document.createElement('p');
  msg.className = 'target-msg mt-1 text-[13px]';
  msg.dataset.tone = tone;
  msg.textContent = t.manual ? (t.manual === 'queued' ? 'En cola…' : 'Comprobando…') :
    (statusMessages[t.reason || t.status] || t.status);
  body.append(title, msg);
  if (t.checked_at) {
    const when = document.createElement('p');
    when.className = 'mt-0.5 text-xs text-[#8596b0]';
    when.textContent = 'Última comprobación: ' + new Date(t.checked_at).toLocaleString('es');
    body.append(when);
  }
  info.append(dot, body);
  const actions = document.createElement('div');
  actions.className = 'flex shrink-0 gap-2';
  const syncDisabled = !!t.manual || (!!t.reason && t.status !== 'error') ||
    ['record_unavailable', 'zone_out_of_scope', 'configuration_unavailable'].includes(t.reason);
  for (const [label, kind, cls, action, disabled] of [
    ['Sincronizar ahora', 'sync', 'target-btn-sync', () => mutate('/api/dashboard/sync', t), syncDisabled],
    ['Quitar', 'del', 'target-btn-del', () => mutate('/api/dashboard/targets/remove', t), false],
  ]) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'target-btn ' + cls;
    button.append(icon(kind, kind === 'sync' && !!t.manual), label);
    button.setAttribute('aria-label', label + ' ' + t.name);
    button.disabled = saving || disabled;
    button.addEventListener('click', action);
    actions.append(button);
  }
  row.append(info, actions);
  return row;
}

function updateTarget() {
  watchedTargets.replaceChildren(...targets.map(targetRow));
  watchedCount.textContent = targets.length + (targets.length === 1 ? ' registro' : ' registros');
  if (!targets.length) {
    const empty = document.createElement('p');
    empty.className = 'p-6 text-[#93a4bd]';
    empty.textContent = 'Ningún registro vigilado';
    watchedTargets.append(empty);
  }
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
    syncStatus.dataset.tone = data.error_count > 0 ? 'error' : 'ok';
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
