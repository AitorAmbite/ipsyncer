(() => {
  const panel = document.querySelector('#private-panel');
  const logout = document.querySelector('#logout');
  const logoutError = document.querySelector('#logout-error');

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
})();
