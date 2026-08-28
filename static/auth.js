// Logic for login.html and register.html. Each page calls its init
// function once its form exists in the DOM.

function showAuthError(message) {
  const el = document.getElementById("auth-error");
  el.textContent = message;
  el.hidden = false;
}

function initLoginPage() {
  document.getElementById("login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const form = e.target;
    const body = JSON.stringify({
      username: form.username.value.trim(),
      password: form.password.value,
    });

    const res = await api("/login", { method: "POST", body });
    if (!res.ok) {
      showAuthError((await res.text()) || "Invalid username or password.");
      return;
    }
    window.location.href = "/dashboard.html";
  });
}

function initRegisterPage() {
  document.getElementById("register-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const form = e.target;
    const username = form.username.value.trim();
    const password = form.password.value;
    const payload = {
      username,
      password,
      first_name: form.first_name.value.trim(),
      last_name: form.last_name.value.trim(),
      email: form.email.value.trim(),
      date_of_birth: form.date_of_birth.value,
    };

    const res = await api("/register", { method: "POST", body: JSON.stringify(payload) });
    if (!res.ok) {
      showAuthError((await res.text()) || "Could not create that account.");
      return;
    }

    // Register doesn't log you in on the backend — chain a login with
    // the same credentials so it feels like one step to the user.
    const loginRes = await api("/login", { method: "POST", body: JSON.stringify({ username, password }) });
    if (!loginRes.ok) {
      window.location.href = "/login.html";
      return;
    }
    window.location.href = "/dashboard.html";
  });
}
