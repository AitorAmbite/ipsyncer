const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {randomBytes} = require('node:crypto');
const {mkdtemp, rm} = require('node:fs/promises');
const {createServer} = require('node:net');
const {tmpdir} = require('node:os');
const {join, resolve} = require('node:path');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require('playwright');

async function main() {
  const temp = await mkdtemp(join(tmpdir(), 'ipsyncer-browser-'));
  let app;
  let browser;
  try {
    const probe = createServer().listen(0, '127.0.0.1');
    await once(probe, 'listening');
    const {port} = probe.address();
    await new Promise((done) => probe.close(done));
    const host = `127.0.0.1:${port}`;
    const origin = `http://${host}`;
    const password = randomBytes(24).toString('hex');

    app = spawn(resolve(process.argv[2] || './ipsyncer'), [], {
      stdio: 'inherit',
      env: {
        ...process.env,
        IPSYNCER_ADDR: host,
        IPSYNCER_DB_PATH: join(temp, 'ipsyncer.db'),
        IPSYNCER_PUBLIC_ORIGIN: origin,
        IPSYNCER_COOKIE_SECURE: 'false',
        IPSYNCER_JWT_SECRET: randomBytes(32).toString('hex'),
        IPSYNCER_ADMIN_PASSWORD: password,
      },
    });
    let started = false;
    for (let attempt = 0; attempt < 100; attempt++) {
      if (app.exitCode !== null) throw new Error('IpSyncer salió antes de responder');
      try {
        started = (await fetch(origin + '/login')).ok;
      } catch {
        await delay(50);
      }
      if (started) break;
    }
    assert.ok(started, 'IpSyncer debe responder antes de probar el navegador');

    browser = await chromium.launch();
    const page = await browser.newPage({viewport: {width: 360, height: 800}});
    await page.goto(origin + '/dashboard');
    await page.getByRole('heading', {name: 'Iniciar sesión'}).waitFor();
    assert.match(page.url(), /\/login\?reason=session$/);
    await page.keyboard.press('Tab');
    assert.equal(await page.locator(':focus').getAttribute('id'), 'username');
    assert.ok(await page.locator(':focus').evaluate((el) => getComputedStyle(el).outlineStyle !== 'none'));
    await page.keyboard.type('admin');
    await page.keyboard.press('Tab');
    await page.keyboard.type('incorrecta');
    await page.getByRole('button', {name: 'Mostrar'}).click();
    assert.equal(await page.locator('#password').getAttribute('type'), 'text');
    await page.getByRole('button', {name: 'Ocultar'}).click();
    assert.equal(await page.locator('#password').getAttribute('type'), 'password');
    await page.getByRole('button', {name: 'Entrar'}).click();
    await page.getByText('Usuario o contraseña incorrectos.').waitFor();
    assert.equal(await page.locator('#username').inputValue(), 'admin');
    assert.equal(await page.locator('#password').inputValue(), '');
    let releaseDashboard;
    const pendingDashboard = new Promise((resolve) => { releaseDashboard = resolve; });
    const pauseDashboard = async (route) => {
      await pendingDashboard;
      await route.continue();
    };
    await page.route('**/api/dashboard', pauseDashboard);
    await page.locator('#password').fill(password);
    await page.locator('#password').press('Enter');
    await page.getByText('Cargando registros DNS…').waitFor();
    assert.equal(await page.locator('#private-panel:visible').count(), 0);
    releaseDashboard();
    await page.getByText('No hay registros DNS disponibles.').waitFor();
    await page.unroute('**/api/dashboard', pauseDashboard);
    assert.equal(await page.locator('#records tr').count(), 0);
    assert.equal(await page.locator('#public-ip').textContent(), 'Sin datos');
    assert.equal(await page.locator('#watched').textContent(), '0');
    assert.ok(await page.getByRole('button', {name: 'Sincronizar ahora'}).isDisabled());
    assert.equal(await page.locator('body').evaluate((el) => getComputedStyle(el).backgroundColor), 'rgb(10, 15, 26)');
    for (const width of [360, 1440]) {
      await page.setViewportSize({width, height: 800});
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    }

    // Only the browser test intercepts the response. The application still serves an empty collection.
    let failing = false;
    const endpoint = '**/api/dashboard';
    await page.route(endpoint, async (route) => {
      if (failing) {
        failing = false;
        return route.fulfill({status: 503, json: {error: {code: 'unavailable'}}});
      }
      return route.fulfill({json: {
        public_ip: null, watched_count: 2,
        records: [
          {name: 'nodo-a', zone: 'uno.test', type: 'A', content: '<b>literal</b>'},
          {name: 'nodo-b', zone: 'dos.test', type: 'A', content: '192.0.2.1'},
        ],
      }});
    });
    failing = true;
    await page.reload();
    await page.getByText('No se pudieron consultar los registros DNS.').waitFor();
    await page.getByRole('button', {name: 'Reintentar'}).click();
    await page.getByText('nodo-b', {exact: true}).waitFor();
    assert.equal(await page.locator('#records b').count(), 0);
    await page.getByLabel('Zona DNS').selectOption('uno.test');
    assert.equal(await page.locator('#records tr').count(), 1);
    assert.match(await page.locator('#records').textContent(), /nodo-a/);
    await page.getByRole('searchbox', {name: 'Buscar registro'}).fill('literal');
    assert.equal(await page.locator('#records tr').count(), 1);
    await page.getByRole('searchbox', {name: 'Buscar registro'}).fill('sin coincidencia');
    await page.getByText('Ningún registro coincide con el filtro.').waitFor();
    assert.equal(await page.locator('#records tr').count(), 0);
    assert.equal(await page.locator('#watched').textContent(), '2');

    await page.unroute(endpoint);
    await page.getByRole('button', {name: 'Cerrar sesión'}).click();
    await page.getByRole('heading', {name: 'Iniciar sesión'}).waitFor();
    assert.equal((await page.context().cookies()).filter((cookie) => cookie.name === 'ipsyncer_session').length, 0);
    await page.goBack();
    assert.equal(await page.locator('#private-panel:visible').count(), 0);
    await page.goto(origin + '/dashboard');
    assert.match(page.url(), /\/login\?reason=session$/);
    console.log('Chromium: login, navegación con teclado, estados, filtros, tamaños y cierre de sesión verificados.');
  } finally {
    await browser?.close();
    if (app && app.pid && app.exitCode === null && app.signalCode === null) {
      const closed = once(app, 'exit');
      app.kill('SIGTERM');
      await closed;
    }
    await rm(temp, {recursive: true, force: true});
  }
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
