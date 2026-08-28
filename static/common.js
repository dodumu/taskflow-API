// Shared across every page: a tiny fetch wrapper (so the session cookie
// is always sent) and a toast helper for lightweight error messages.

async function api(path, options = {}) {
  return fetch(path, {
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    ...options,
  });
}

function showToast(message) {
  let toast = document.getElementById("toast");
  if (!toast) {
    toast = document.createElement("div");
    toast.id = "toast";
    toast.className = "toast";
    toast.setAttribute("role", "status");
    toast.setAttribute("aria-live", "polite");
    document.body.appendChild(toast);
  }
  toast.textContent = message;
  toast.hidden = false;
  clearTimeout(showToast._t);
  showToast._t = setTimeout(() => { toast.hidden = true; }, 3500);
}

// Returns the logged-in user ({id, username}) or null. Every page uses
// this to decide where the visitor is allowed to be.
async function getSession() {
  try {
    const res = await api("/me");
    if (res.ok) return res.json();
  } catch (_) { /* treat network errors as "not logged in" */ }
  return null;
}
