const form = document.querySelector('#login');
const password = document.querySelector('#password');
const toggle = document.querySelector('#toggle-password');
const submit = document.querySelector('#submit-login');
const error = document.querySelector('#login-error');

toggle.addEventListener('click', () => {
  const hidden = password.type === 'password';
  password.type = hidden ? 'text' : 'password';
  toggle.textContent = hidden ? 'Ocultar' : 'Mostrar';
});

let pending = false;
form.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (pending) return;
  pending = true;
  submit.disabled = true;
  error.hidden = true;
  try {
    const response = await fetch(form.action, {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify(Object.fromEntries(new FormData(form))),
    });
    if (response.ok) {
      window.location.replace('/dashboard');
      return;
    }
    const result = await response.json();
    error.textContent = result.error.message;
  } catch {
    error.textContent = 'No se pudo iniciar sesión. Inténtalo de nuevo.';
  }
  password.value = '';
  error.hidden = false;
  submit.disabled = false;
  pending = false;
  password.focus();
});
submit.disabled = false;
