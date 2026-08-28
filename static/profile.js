// Logic for profile.html — a read-only view of the logged-in user's
// account details, sourced entirely from GET /me.

function initials(firstName, lastName) {
  const a = (firstName || "").trim()[0] || "";
  const b = (lastName || "").trim()[0] || "";
  return (a + b).toUpperCase() || "?";
}

function formatDate(value) {
  const date = new Date(value);
  if (isNaN(date)) return value || "—";
  return date.toLocaleDateString(undefined, { year: "numeric", month: "long", day: "numeric" });
}

async function renderProfile() {
  const user = await requireSession();
  if (!user) return; // requireSession already redirected to /login.html

  document.getElementById("profile-avatar").textContent = initials(user.first_name, user.last_name);
  document.getElementById("profile-name").textContent = `${user.first_name} ${user.last_name}`.trim();
  document.getElementById("profile-username").textContent = "@" + user.username;
  document.getElementById("profile-email").textContent = user.email;
  document.getElementById("profile-dob").textContent = formatDate(user.date_of_birth);
  document.getElementById("profile-created").textContent = formatDate(user.created_at);
}

async function handleLogout() {
  await api("/logout", { method: "POST" });
  window.location.href = "/";
}

document.getElementById("logout-btn").addEventListener("click", handleLogout);
renderProfile();
