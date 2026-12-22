// The log's filters apply at once: a choice submits the form, the number field after a short pause. The page reloads,
// so the focus is put back in the field being typed in. A number typed shows that team, so the event chosen before is
// let go. In the detail panel's folds, Enter in a field acts with the button beside it, and a time to add starts as now.
const form = document.getElementById("log-filters");
const pauseMs = 400;
let pause;

const submit = (field) => {
  sessionStorage.setItem("log-focus", field.name);
  form.requestSubmit();
};

form.addEventListener("change", (event) => {
  clearTimeout(pause);
  submit(event.target);
});
for (const field of form.querySelectorAll("[data-after-pause]")) {
  field.addEventListener("input", () => {
    clearTimeout(pause);
    pause = setTimeout(() => {
      if (field.name === "only") form.elements.event?.remove();
      submit(field);
    }, pauseMs);
  });
}

const focused = sessionStorage.getItem("log-focus");
sessionStorage.removeItem("log-focus");
const field = focused && form.elements[focused];
if (field) {
  field.focus();
  field.setSelectionRange?.(field.value.length, field.value.length);
}

// A fold's form holds several actions, and Enter in a field submits it with its first button, whatever the field: such
// a submission is sent again with the button of the field's own row. Handled on submit rather than on the key, which
// may reach the form as more than one event.
document.addEventListener("submit", (event) => {
  const field = document.activeElement;
  if (!event.target.matches("form[data-fix]") || !field?.matches("input") || !event.target.contains(field)) return;
  const button = field.closest(".fold-row").querySelector("button");
  if (!button || button === event.submitter) return;
  event.preventDefault();
  // A form ignores a submission asked while it handles one.
  setTimeout(() => event.target.requestSubmit(button));
});

document.addEventListener("toggle", (event) => {
  if (!event.target.open) return;
  for (const input of event.target.querySelectorAll("[data-now]")) {
    if (!input.value) input.value = new Date().toTimeString().slice(0, 8);
  }
}, true);
