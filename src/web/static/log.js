// The log's filters apply at once: a choice submits the form, the number field after a short pause. The page reloads,
// so the focus is put back in the field being typed in.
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
    pause = setTimeout(() => submit(field), pauseMs);
  });
}

const focused = sessionStorage.getItem("log-focus");
sessionStorage.removeItem("log-focus");
const field = focused && form.elements[focused];
if (field) {
  field.focus();
  field.setSelectionRange?.(field.value.length, field.value.length);
}
