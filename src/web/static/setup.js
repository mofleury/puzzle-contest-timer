// The setup pages on top of their plain forms: fields saved as they are left, lists filtered as typed, the team
// panel's members picked from the participants, and a team with unsaved changes never left without asking.

const fold = (text) =>
  text.normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase().replace(/\s+/g, " ").trim();

// The setup's own rule for one person's name: case and extra spaces do not count.
const sameName = (a, b) => a.trim().replace(/\s+/g, " ").toLowerCase() === b.trim().replace(/\s+/g, " ").toLowerCase();

const json = (id) => JSON.parse(document.getElementById(id)?.textContent || "null") || [];

// A field is saved in the background, so the focus stays where the organizer moved it; the parts of the page the save
// changes (message, toast, spelled-out date, list) are taken from the page the server answers with.
async function save(form) {
  const response = await fetch(form.action, {
    method: "POST",
    body: new URLSearchParams(new FormData(form)),
    keepalive: true,
  });
  const page = new DOMParser().parseFromString(await response.text(), "text/html");
  for (const part of page.querySelectorAll("[data-swap][id]")) {
    document.getElementById(part.id)?.replaceWith(document.adoptNode(part));
  }
  if (!new URL(response.url).searchParams.has("error")) {
    for (const field of form.elements) {
      if ("defaultValue" in field) field.defaultValue = field.value;
    }
  }
  document.dispatchEvent(new CustomEvent("setup-swapped"));
}

for (const form of document.querySelectorAll("form.autosave")) {
  const changed = () => [...form.elements].some((field) => "defaultValue" in field && field.value !== field.defaultValue);
  form.addEventListener("focusout", () => {
    if (changed()) save(form);
  });
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (changed()) save(form);
  });
}

function listFilter({ search, round, rows, noMatch, links }) {
  const apply = () => {
    const query = fold(search.value);
    let shown = 0;
    for (const row of rows()) {
      const matches =
        (!query || (row.dataset.number || "").startsWith(query) || fold(row.dataset.search).includes(query)) &&
        (!round || !round.value || row.dataset.round === round.value);
      row.hidden = !matches;
      if (matches) shown++;
    }
    const noMatchText = noMatch();
    if (noMatchText) noMatchText.hidden = shown > 0;
    const settings = { q: search.value.trim(), round: round ? round.value : "" };
    for (const link of [...links(), location]) {
      const url = new URL(link.href);
      for (const [name, value] of Object.entries(settings)) {
        if (value) url.searchParams.set(name, value);
        else url.searchParams.delete(name);
      }
      if (link === location) history.replaceState(null, "", url);
      else link.href = url;
    }
  };
  search.addEventListener("input", apply);
  round?.addEventListener("change", apply);
  document.addEventListener("setup-swapped", apply);
  apply();
}

const teamSearch = document.getElementById("team-search");
if (teamSearch) {
  listFilter({
    search: teamSearch,
    round: document.getElementById("team-round-filter"),
    rows: () => document.querySelectorAll("#teams-list tbody tr"),
    noMatch: () => document.getElementById("teams-no-match"),
    links: () => document.querySelectorAll("#teams-list a, #new-team-link"),
  });
}

const participantSearch = document.getElementById("participant-search");
if (participantSearch) {
  listFilter({
    search: participantSearch,
    rows: () => document.querySelectorAll("#participants-list tbody tr"),
    noMatch: () => document.getElementById("participants-no-match"),
    links: () => document.querySelectorAll("#participants-list a"),
  });
}

const newParticipant = document.getElementById("new-participant-name");
if (newParticipant) {
  const names = json("participant-names");
  const warning = document.getElementById("name-taken");
  const add = newParticipant.form.querySelector("button[type=submit]");
  const check = () => {
    const taken = names.some((name) => sameName(name, newParticipant.value));
    warning.hidden = !taken;
    add.disabled = taken;
  };
  newParticipant.addEventListener("input", check);
  check();
}

const teamForm = document.getElementById("team-form");
if (teamForm) {
  const choices = json("member-choices");
  const chips = document.getElementById("team-members");
  const noMembers = document.getElementById("team-no-members");
  const search = document.getElementById("member-search");
  const suggestions = document.getElementById("member-suggestions");
  const noMatch = document.getElementById("member-no-match");
  const memberIDs = () => [...chips.querySelectorAll('input[name="member"]')].map((input) => input.value);

  const addMember = (choice) => {
    const chip = document.createElement("li");
    chip.className = "chip";
    const name = document.createElement("span");
    name.textContent = choice.name;
    name.title = choice.name;
    const input = document.createElement("input");
    Object.assign(input, { type: "hidden", name: "member", value: choice.id });
    const remove = document.createElement("button");
    Object.assign(remove, { type: "button", className: "chip-remove", textContent: "×", title: chips.dataset.remove });
    remove.setAttribute("aria-label", chips.dataset.remove);
    chip.append(name, input, remove);
    chips.append(chip);
    noMembers.hidden = true;
  };

  const suggest = () => {
    const query = fold(search.value);
    suggestions.replaceChildren();
    const named = query ? choices.filter((choice) => fold(choice.name).includes(query)) : [];
    noMatch.hidden = !query || named.length > 0;
    for (const choice of named.filter((c) => !memberIDs().includes(c.id)).slice(0, 8)) {
      const button = document.createElement("button");
      button.type = "button";
      const name = document.createElement("span");
      name.className = "ellipsis";
      name.textContent = choice.name;
      const where = document.createElement("span");
      where.className = "muted";
      where.textContent = choice.teams || suggestions.dataset.noTeam;
      button.append(name, where);
      button.addEventListener("click", () => {
        addMember(choice);
        search.value = "";
        suggest();
        search.focus();
      });
      suggestions.append(button);
    }
  };
  search.addEventListener("input", suggest);
  search.addEventListener("keydown", (event) => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    suggestions.querySelector("button")?.click();
  });
  // Enter here picks a participant; the browser would otherwise also submit the team.
  search.addEventListener("keypress", (event) => {
    if (event.key === "Enter") event.preventDefault();
  });
  chips.addEventListener("click", (event) => {
    const remove = event.target.closest(".chip-remove");
    if (!remove) return;
    remove.closest(".chip").remove();
    noMembers.hidden = memberIDs().length > 0;
  });

  const number = document.getElementById("team-number");
  const round = document.getElementById("team-round");
  if (teamForm.dataset.new === "true") {
    let suggested = round.selectedOptions[0]?.dataset.next;
    round.addEventListener("change", () => {
      const next = round.selectedOptions[0].dataset.next;
      if (number.value === suggested) number.value = next;
      suggested = next;
    });
  }

  const serialize = () => new URLSearchParams(new FormData(teamForm)).toString();
  const saved = serialize();
  const dirty = () => teamForm.dataset.dirty === "true" || serialize() !== saved;
  let leaving = false;
  document.addEventListener("submit", (event) => {
    if (event.target === teamForm || event.target.id === "team-delete") leaving = true;
  });
  window.addEventListener("beforeunload", (event) => {
    if (!leaving && dirty()) event.preventDefault();
  });

  const dialog = document.getElementById("unsaved-dialog");
  document.addEventListener(
    "click",
    (event) => {
      const link = event.target.closest("a[href]");
      if (!link || link.target === "_blank") return;
      if (link.hasAttribute("data-discard") || !dirty()) {
        leaving = true;
        return;
      }
      event.preventDefault();
      document.getElementById("unsaved-text").textContent = teamForm.dataset.unsaved;
      dialog.returnValue = "";
      dialog.onclose = () => {
        if (dialog.returnValue === "save") {
          const target = new URL(link.href);
          document.getElementById("team-next").value = target.pathname + target.search + target.hash;
          teamForm.requestSubmit();
        } else if (dialog.returnValue === "discard") {
          leaving = true;
          location.href = link.href;
        }
      };
      dialog.showModal();
    },
    true,
  );
}

// Badges: the Badges tab prints every badge; the team panel prints its saved team's badge alone.
document.addEventListener("click", (event) => {
  const button = event.target.closest("[data-print], [data-print-badge]");
  if (!button) return;
  if (button.hasAttribute("data-print-badge")) {
    document.body.classList.add("print-one");
    window.addEventListener("afterprint", () => document.body.classList.remove("print-one"), { once: true });
  }
  window.print();
});
