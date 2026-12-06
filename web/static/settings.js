(() => {
  const panel = document.getElementById('private-panel');
  const form = document.getElementById('sync-settings');
  const field = document.getElementById('interval-minutes');
  const save = document.getElementById('save-settings');
  const status = document.getElementById('settings-status');
  const error = document.getElementById('settings-error');
  const retry = document.getElementById('retry-settings');
  let saved;

  async function settings(options) {
    const response = await fetch('/api/settings', options);
    if (response.status === 401) {
      panel.hidden = true;
      window.location.replace('/login?reason=session');
      return;
    }
    const data = await response.json();
    if (!response.ok) throw new Error(data.error?.message);
    saved = data.interval_minutes;
    field.value = saved;
    return data;
  }

  async function load() {
    field.disabled = save.disabled = true;
    retry.hidden = true;
    error.textContent = '';
    status.textContent = 'Cargando intervalo…';
    try {
      if (!await settings()) return;
      field.disabled = save.disabled = false;
    } catch (failure) {
      error.textContent = failure.message || 'No se pudo consultar el intervalo.';
      retry.hidden = false;
    } finally {
      status.textContent = '';
    }
  }

  form.addEventListener('submit', async event => {
    event.preventDefault();
    const minutes = field.valueAsNumber;
    field.disabled = save.disabled = true;
    error.textContent = '';
    status.textContent = 'Guardando…';
    let leaving = false;
    try {
      leaving = !await settings({
        method: 'POST', headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({interval_minutes: minutes}),
      });
      if (!leaving) status.textContent = 'Intervalo guardado.';
    } catch (failure) {
      field.value = saved;
      status.textContent = '';
      error.textContent = failure.message || 'No se pudo guardar el intervalo.';
    } finally {
      if (!leaving) field.disabled = save.disabled = false;
    }
  });
  retry.addEventListener('click', load);
  load();
})();
