// Logic for dashboard.html. Guards the page behind a valid session,
// then handles everything task-related.

const STATUSES = ["pending", "in-progress", "done"];
let tasksById = new Map();

// ---------- session guard ----------
// This page only renders anything once we know who's logged in. If
// there's no valid session cookie, there's nothing to protect the
// dashboard's contents from a curious visitor — the real protection is
// server-side (every /tasks request still requires the cookie) — but
// bouncing straight to /login.html keeps the experience honest.

async function guardPage() {
  const user = await requireSession();
  if (!user) return; // requireSession already redirected to /login.html
  document.getElementById("username-display").textContent = "@" + user.username;
  loadTasks();
}

async function handleLogout() {
  await api("/logout", { method: "POST" });
  window.location.href = "/";
}

// ---------- tasks ----------

async function loadTasks() {
  const res = await api("/tasks");
  if (res.status === 401) { window.location.href = "/login.html"; return; }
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

document.getElementById("logout-btn").addEventListener("click", handleLogout);
document.getElementById("task-form").addEventListener("submit", createTask);
guardPage();
