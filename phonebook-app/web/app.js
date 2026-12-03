"use strict";

const $ = (selector) => document.querySelector(selector);
const list = $("#list"),
  editor = $("#editor"),
  form = $("#form"),
  confirmation = $("#confirmation");
let contacts = [],
  editing = null,
  deleting = null,
  busy = false;

async function api(path = "", options = {}) {
  const result = await fetch("/api/contacts" + path, {
    ...options,
    headers: { "Content-Type": "application/json" },
  });
  if (result.status === 204) return;
  const data = await result.json();
  if (!result.ok) throw new Error(data.error || "Не удалось выполнить запрос");
  return data;
}

function el(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text;
  return node;
}

function name(p) {
  return [p.fam, p.name, p.otc].filter(Boolean).join(" ");
}

function address(p) {
  return [
    p.street,
    p.building && "д. " + p.building,
    p.building_k && "корп. " + p.building_k,
    p.appr && "кв. " + p.appr,
  ]
    .filter(Boolean)
    .join(", ");
}

function notice(message, error = false) {
  $("#notice").textContent = message;
  $("#notice").classList.toggle("error", error);
}
const filters = [...document.querySelectorAll("[data-filter]")];

function updateChoices() {
  for (const field of [
    "fam",
    "name",
    "otc",
    "street",
    "building",
    "building_k",
    "appr",
  ]) {
    const values = [
      ...new Set(
        contacts
          .map((p) => p[field])
          .filter(
            (value) =>
              value !== null &&
              value !== undefined &&
              value !== "" &&
              !(field === "appr" && value === 0),
          )
          .map(String),
      ),
    ].sort((a, b) => a.localeCompare(b, "ru", { numeric: true }));
    const options = () =>
      values.map((value) => {
        const option = el("option", "", value);
        option.value = value;
        return option;
      });
    $("#values-" + field).replaceChildren(...options());
    const select = filters.find((select) => select.dataset.filter === field);
    if (select) {
      const selected = select.value;
      select.replaceChildren(select.options[0], ...options());
      select.value = values.includes(selected) ? selected : "";
    }
  }
}

function emptyRow(message) {
  const row = el("tr", "", "");
  const cell = el("td", "empty", message);
  cell.colSpan = 9;
  row.append(cell);
  list.replaceChildren(row);
}

function render() {
  const query = $("#search").value.trim().toLocaleLowerCase("ru");
  const filtered = query || filters.some((select) => select.value);
  const items = contacts.filter(
    (p) =>
      (name(p) + " " + p.tel + " " + address(p))
        .toLocaleLowerCase("ru")
        .includes(query) &&
      filters.every(
        (select) =>
          !select.value || String(p[select.dataset.filter]) === select.value,
      ),
  );
  $("#count").textContent = filtered
    ? items.length + " / " + contacts.length
    : contacts.length;
  $("#reset-filters").disabled = !filtered;
  list.replaceChildren();
  if (!items.length) {
    emptyRow(
      filtered
        ? "Ничего не найдено. Измените поиск или сбросьте фильтры."
        : "Контактов пока нет. Добавьте первый контакт.",
    );
    return;
  }
  items.forEach((p) => {
    const row = el("tr", "", "");
    for (const field of [
      "fam",
      "name",
      "otc",
      "tel",
      "street",
      "building",
      "building_k",
      "appr",
    ]) {
      const cell = el("td", "", p[field] || "—");
      if (field === "tel") {
        const phone = el("a", "phone", p.tel);
        phone.href = "tel:" + p.tel.replace(/[^+0-9]/g, "");
        cell.replaceChildren(phone);
      }
      row.append(cell);
    }
    const cell = el("td", "", "");
    const actions = el("div", "actions", "");
    const edit = el("button", "text-button", "Изменить");
    edit.setAttribute("aria-label", "Редактировать " + name(p));
    edit.onclick = () => openEditor(p);
    const remove = el("button", "text-button remove", "Удалить");
    remove.setAttribute("aria-label", "Удалить " + name(p));
    remove.onclick = () => {
      deleting = p;
      $("#delete-name").textContent = name(p);
      $("#delete-error").textContent = "";
      confirmation.showModal();
    };
    actions.append(edit, remove);
    cell.append(actions);
    row.append(cell);
    list.append(row);
  });
}

async function load() {
  $("#reload").disabled = true;
  try {
    contacts = await api();
    updateChoices();
    render();
    return true;
  } catch (error) {
    notice("Не удалось загрузить контакты. " + error.message, true);
    if (!contacts.length)
      emptyRow("Проверьте соединение и нажмите «Обновить список».");
    return false;
  } finally {
    $("#reload").disabled = false;
  }
}

function openEditor(p = null) {
  editing = p;
  form.reset();
  $("#form-error").textContent = "";
  $("#editor-title").textContent = p
    ? "Редактировать контакт"
    : "Новый контакт";
  if (p)
    for (const input of form.querySelectorAll("input"))
      input.value = p[input.name] || "";
  editor.showModal();
}
$("#add").onclick = () => openEditor();
$("#search").oninput = render;
filters.forEach((select) => {
  select.onchange = render;
});
$("#reset-filters").onclick = () => {
  $("#search").value = "";
  filters.forEach((select) => {
    select.value = "";
  });
  render();
};
$("#reload").onclick = () => {
  notice("");
  load();
};
document.querySelectorAll(".close").forEach(
  (button) =>
    (button.onclick = () => {
      if (!busy) editor.close();
    }),
);
editor.addEventListener("cancel", (event) => {
  if (busy) event.preventDefault();
});
confirmation.addEventListener("cancel", (event) => {
  if (busy) event.preventDefault();
});
form.onsubmit = async (event) => {
  event.preventDefault();
  if (busy) return;
  const data = Object.fromEntries(new FormData(form));
  data.appr = Number(data.appr || 0);
  busy = true;
  $("#save").disabled = true;
  $("#form-error").textContent = "";
  try {
    await api(editing ? "/" + editing.uid : "", {
      method: editing ? "PUT" : "POST",
      body: JSON.stringify(data),
    });
    editor.close();
    notice("Контакт сохранён");
    await load();
  } catch (error) {
    $("#form-error").textContent = error.message;
  } finally {
    busy = false;
    $("#save").disabled = false;
  }
};
$("#cancel-delete").onclick = () => {
  if (!busy) confirmation.close();
};
$("#confirm-delete").onclick = async () => {
  if (busy || !deleting) return;
  busy = true;
  $("#confirm-delete").disabled = true;
  try {
    await api("/" + deleting.uid, { method: "DELETE" });
    confirmation.close();
    notice("Контакт удалён");
    await load();
  } catch (error) {
    $("#delete-error").textContent = error.message;
  } finally {
    busy = false;
    $("#confirm-delete").disabled = false;
  }
};
load();
