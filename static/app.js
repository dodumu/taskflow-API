// TaskFlow frontend — talks to the Go API served from the same origin,
// so no CORS setup is needed and the session cookie just works.

const STATUSES = ["pending", "in-progress", "done"];

let tasksById = new Map();

// ---------- tiny fetch wrapper ----------

async function api(path, options = {}) {
  const res = await fetch(path, {
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  return res;
}

function showToast(message) {
  const toast = document.getElementById("toast");
  toast.textContent = message;
  toast.hidden = false;
  clearTimeout(showToast._t);
  showToast._t = setTimeout(() => { toast.hidden = true; }, 3500);
}

// ---------- view switching ----------

function showAuth() {
  document.getElementById("app-header").hidden = true;
  document.getElementById("app-view").hidden = true;
  document.getElementById("auth-view").hidden = false;
}

function showApp(user) {
  document.getElementById("auth-view").hidden = true;
  document.getElementById("app-header").hidden = false;
  document.getElementById("app-view").hidden = false;
  document.getElementById("username-display").textContent = "@" + user.username;
  loadTasks();
}

// ---------- session bootstrap ----------

async function checkSession() {
  try {
    const res = await api("/me");
    if (res.ok) {
      showApp(await res.json());
      return;
    }
  } catch (_) { /* fall through to auth */ }
  showAuth();
}

// ---------- auth forms ----------

function setupAuthTabs() {
  const tabs = document.querySelectorAll(".tab");
  const loginForm = document.getElementById("login-form");
  const registerForm = document.getElementById("register-form");

  tabs.forEach((tab) => {
    tab.addEventListener("click", () => {
      tabs.forEach((t) => { t.classList.remove("active"); t.setAttribute("aria-selected", "false"); });
      tab.classList.add("active");
      tab.setAttribute("aria-selected", "true");
      const isLogin = tab.dataset.tab === "login";
      loginForm.hidden = !isLogin;
      registerForm.hidden = isLogin;
      hideAuthError();
    });
  });
}

function showAuthError(message) {
  const el = document.getElementById("auth-error");
  el.textContent = message;
  el.hidden = false;
}

function hideAuthError() {
  document.getElementById("auth-error").hidden = true;
}

async function handleLogin(e) {
  e.preventDefault();
  hideAuthError();
  const form = e.target;
  const body = JSON.stringify({
    username: form.username.value.trim(),
    password: form.password.value,
  });

  const res = await api("/login", { method: "POST", body });
  if (!res.ok) {
    showAuthError(await res.text() || "Invalid username or password.");
    return;
  }
  form.reset();
  checkSession();
}

async function handleRegister(e) {
  e.preventDefault();
  hideAuthError();
  const form = e.target;
  const username = form.username.value.trim();
  const password = form.password.value;

  const res = await api("/register", { method: "POST", body: JSON.stringify({ username, password }) });
  if (!res.ok) {
    showAuthError(await res.text() || "Could not create that account.");
    return;
  }

  // Register doesn't log you in — chain a login with the same
  // credentials so the flow feels like one step to the user.
  const loginRes = await api("/login", { method: "POST", body: JSON.stringify({ username, password }) });
  if (!loginRes.ok) {
    showAuthError("Account created — please log in.");
    document.querySelector('.tab[data-tab="login"]').click();
    return;
  }
  form.reset();
  checkSession();
}

async function handleLogout() {
  await api("/logout", { method: "POST" });
  tasksById.clear();
  showAuth();
}

// ---------- tasks ----------

async function loadTasks() {
  const res = await api("/tasks");
  if (res.status === 401) { showAuth(); return; }
  if (!res.ok) { showToast("Couldn't load tasks."); return; }

  const tasks = await res.json();
  tasksById = new Map(tasks.map((t) => [t.id, t]));
  render();
}

function render() {
  STATUSES.forEach((status) => {
    document.getElementById(`cards-${status}`).innerHTML = "";
  });

  const counts = { pending: 0, "in-progress": 0, done: 0 };
  let total = 0;
  let done = 0;

  for (const task of tasksById.values()) {
    total++;
    if (task.status === "done") done++;
    const bucket = STATUSES.includes(task.status) ? task.status : "pending";
    counts[bucket]++;
    document.getElementById(`cards-${bucket}`).appendChild(buildCard(task));
  }

  STATUSES.forEach((status) => {
    document.getElementById(`count-${status}`).textContent = counts[status];
  });

  document.getElementById("empty-state").hidden = total > 0;

  const pct = total === 0 ? 0 : Math.round((done / total) * 100);
  const fill = document.getElementById("flow-bar-fill");
  fill.style.width = pct + "%";
  fill.parentElement.setAttribute("aria-valuenow", String(pct));
}

function buildCard(task) {
  const tpl = document.getElementById("card-template");
  const node = tpl.content.firstElementChild.cloneNode(true);

  node.dataset.id = task.id;

  const dot = node.querySelector(".priority-dot");
  dot.dataset.priority = task.priority;

  node.querySelector(".card-title").textContent = task.title;
  node.querySelector(".card-desc").textContent = task.description || "";
  node.querySelector(".card-desc").hidden = !task.description;

  const date = new Date(task.created_at);
  node.querySelector(".card-date").textContent = isNaN(date) ? "" : date.toLocaleDateString(undefined, { month: "short", day: "numeric" });

  const statusSelect = node.querySelector(".status-select");
  statusSelect.value = STATUSES.includes(task.status) ? task.status : "pending";
  statusSelect.addEventListener("change", () => updateTask(task.id, { status: statusSelect.value }));

  node.querySelector(".delete-btn").addEventListener("click", () => deleteTask(task.id));

  const viewEl = node.querySelector(".card-view");
  const editEl = node.querySelector(".card-edit");
  const editTitle = node.querySelector(".edit-title");
  const editDesc = node.querySelector(".edit-desc");
  const editPriority = node.querySelector(".edit-priority");

  node.querySelector(".edit-btn").addEventListener("click", () => {
    editTitle.value = task.title;
    editDesc.value = task.description || "";
    editPriority.value = task.priority;
    viewEl.hidden = true;
    editEl.hidden = false;
    editTitle.focus();
  });

  node.querySelector(".cancel-edit-btn").addEventListener("click", () => {
    editEl.hidden = true;
    viewEl.hidden = false;
  });

  editEl.addEventListener("submit", (e) => {
    e.preventDefault();
    updateTask(task.id, {
      title: editTitle.value.trim(),
      description: editDesc.value.trim(),
      priority: editPriority.value,
    });
  });

  return node;
}

async function createTask(e) {
  e.preventDefault();
  const form = e.target;
  const body = JSON.stringify({
    title: form.title.value.trim(),
    description: form.description.value.trim(),
    priority: form.priority.value,
    status: "pending",
  });

  const res = await api("/tasks", { method: "POST", body });
  if (!res.ok) { showToast("Couldn't add that task."); return; }
  form.reset();
  loadTasks();
}

// The backend's PUT /tasks/{id} replaces all mutable fields at once, so
// any partial update here is merged with the task's current values
// before sending.
async function updateTask(id, changes) {
  const current = tasksById.get(id);
  if (!current) return;

  const body = JSON.stringify({
    title: changes.title ?? current.title,
    description: changes.description ?? current.description,
    status: changes.status ?? current.status,
    priority: changes.priority ?? current.priority,
  });

  const res = await api(`/tasks/${id}`, { method: "PUT", body });
  if (!res.ok) { showToast("Couldn't save that change."); return; }
  loadTasks();
}

async function deleteTask(id) {
  const res = await api(`/tasks/${id}`, { method: "DELETE" });
  if (!res.ok) { showToast("Couldn't delete that task."); return; }
  loadTasks();
}

// ---------- wire up ----------

document.getElementById("login-form").addEventListener("submit", handleLogin);
document.getElementById("register-form").addEventListener("submit", handleRegister);
document.getElementById("logout-btn").addEventListener("click", handleLogout);
document.getElementById("task-form").addEventListener("submit", createTask);
setupAuthTabs();
checkSession();
