const endpoint = document.body.dataset.endpoint;
const columns = JSON.parse(document.body.dataset.columns || "[]");
const rows = document.querySelector("#rows");
const stamp = document.querySelector("#stamp");
const count = document.querySelector("#count");
const active = document.querySelector("#active");
const warnings = document.querySelector("#warnings");
const zones = document.querySelector("#zones");

function pathValue(value, path) {
  return path.split(".").reduce((current, key) => current == null ? current : current[key], value);
}

function format(value) {
  if (value === true) return '<span class="pill ok">Satisfied</span>';
  if (value === false) return '<span class="pill bad">Blocked</span>';
  if (value == null || value === "") return "-";
  if (typeof value === "number") return Number.isInteger(value) ? value : value.toFixed(2);
  if (typeof value === "string" && value.length > 80) return value.slice(0, 77) + "...";
  return String(value);
}

function render(items) {
  rows.innerHTML = "";
  if (!items.length) {
    rows.innerHTML = `<tr><td class="empty" colspan="${columns.length}">No current records</td></tr>`;
    return;
  }
  for (const item of items) {
    const tr = document.createElement("tr");
    tr.innerHTML = columns.map(column => `<td>${format(pathValue(item, column.key))}</td>`).join("");
    rows.appendChild(tr);
  }
}

async function refresh() {
  try {
    const response = await fetch(endpoint, {headers: {Accept: "application/json"}});
    if (!response.ok) throw new Error(`${response.status} ${response.statusText}`);
    const payload = await response.json();
    const items = Array.isArray(payload) ? payload : payload.items || [];
    render(items);
    count.textContent = items.length;
    active.textContent = items.filter(item => item.active === true || item.state === "running" || item.satisfied === true).length;
    warnings.textContent = items.filter(item => item.active === true || item.state === "fault" || item.satisfied === false).length;
    zones.textContent = new Set(items.map(item => item.zone_id).filter(Boolean)).size;
    stamp.textContent = `Updated ${new Date().toLocaleTimeString()}`;
  } catch (error) {
    rows.innerHTML = `<tr><td class="error" colspan="${columns.length}">${error.message}</td></tr>`;
    stamp.textContent = "Update failed";
  }
}

document.querySelector("#refresh").addEventListener("click", refresh);
refresh();
setInterval(refresh, 10000);
