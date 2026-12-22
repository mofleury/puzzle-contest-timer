// The contest menu under the header's contest name (open, create, delete a contest), the notice after a switch, and
// the overlay shown when another tab opened another contest. The menu is a server fragment fetched at each opening.

const header = document.querySelector(".app-header");
const button = header.querySelector(".contest-button");
const panel = Object.assign(document.createElement("div"), { className: "contest-menu", hidden: true });
document.body.append(panel);
let dialog = null;

const closeMenu = () => {
  panel.hidden = true;
  button.setAttribute("aria-expanded", "false");
};

const placeMenu = () => {
  const box = button.getBoundingClientRect();
  panel.style.left = `${Math.max(box.left, 0)}px`;
  panel.style.top = `${box.bottom + 4}px`;
  panel.style.maxHeight = `${window.innerHeight - box.bottom - 16}px`;
};

const openMenu = async () => {
  const url = new URL(button.dataset.menuUrl, location.href);
  url.searchParams.set("back", location.pathname + location.search);
  placeMenu();
  panel.hidden = false;
  button.setAttribute("aria-expanded", "true");
  try {
    const response = await fetch(url, { cache: "no-store" });
    if (!response.ok) throw new Error(String(response.status));
    panel.innerHTML = await response.text();
    wire();
  } catch {
    panel.textContent = button.dataset.errorText;
  }
};

const askBeforeLeaving = (form, otherName) => {
  const body = panel.querySelector(".contest-menu-body");
  const texts = JSON.parse(panel.querySelector(".contest-texts").textContent);
  const current = body.dataset.openName;
  const fill = (text) => text.replace("{current}", current).replace("{other}", otherName);
  dialog = document.createElement("dialog");
  dialog.className = "contest-dialog";
  const title = Object.assign(document.createElement("h2"), { textContent: texts["contests.dialog.title"] });
  const text = Object.assign(document.createElement("p"), { textContent: fill(texts["contests.dialog.text"]) });
  const stay = Object.assign(document.createElement("button"), {
    type: "button",
    textContent: texts["contests.dialog.stay"].replace("{name}", current),
  });
  const go = Object.assign(document.createElement("button"), {
    type: "button",
    className: "danger",
    textContent: texts["contests.dialog.go"].replace("{name}", otherName),
  });
  const buttons = Object.assign(document.createElement("div"), { className: "contest-dialog-buttons" });
  buttons.append(stay, go);
  dialog.append(title, text, buttons);
  stay.addEventListener("click", () => dialog.close());
  go.addEventListener("click", () => form.submit());
  dialog.addEventListener("close", () => {
    dialog.remove();
    dialog = null;
  });
  document.body.append(dialog);
  dialog.showModal();
  stay.focus();
};

const wire = () => {
  const running = panel.querySelector(".contest-menu-body").dataset.running === "true";
  for (const form of panel.querySelectorAll(".contest-open-form, .contest-new-form")) {
    form.addEventListener("submit", (event) => {
      if (!running) return;
      event.preventDefault();
      askBeforeLeaving(form, form.dataset.targetName || form.elements.name.value.trim());
    });
  }
  for (const row of panel.querySelectorAll(".contest-row")) {
    const ask = row.querySelector(".contest-delete-ask");
    const form = row.querySelector(".contest-delete-form");
    if (!form) continue;
    const typed = form.elements.name;
    const go = form.querySelector(".contest-delete-go");
    ask.addEventListener("click", () => {
      form.hidden = !form.hidden;
      ask.setAttribute("aria-expanded", String(!form.hidden));
      if (!form.hidden) typed.focus();
    });
    typed.addEventListener("input", () => {
      go.disabled = typed.value.trim() !== form.dataset.name;
    });
    form.querySelector(".contest-delete-cancel").addEventListener("click", () => {
      form.hidden = true;
      typed.value = "";
      go.disabled = true;
      ask.setAttribute("aria-expanded", "false");
    });
  }
};

button.addEventListener("click", () => (panel.hidden ? openMenu() : closeMenu()));
document.addEventListener("click", (event) => {
  if (!panel.hidden && !dialog && !panel.contains(event.target) && !button.contains(event.target)) closeMenu();
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || dialog || panel.hidden) return;
  event.preventDefault();
  closeMenu();
});
window.addEventListener("resize", () => {
  if (!panel.hidden) placeMenu();
});

document.querySelector(".contest-notice-ok")?.addEventListener("click", (event) => {
  event.target.closest(".contest-notice").hidden = true;
});

const stale = document.querySelector(".contest-stale");
stale.querySelector(".contest-stale-reload").addEventListener("click", () => {
  const url = new URL(location.href);
  url.searchParams.delete("switched");
  url.searchParams.delete("contest_error");
  location.href = url;
});
const status = document.getElementById("app-status");
new MutationObserver(() => {
  const open = status.querySelector("[data-open-contest]");
  if (open && open.dataset.openContest !== header.dataset.contestId) stale.hidden = false;
}).observe(status, { childList: true });
