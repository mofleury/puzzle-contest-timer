// The browser submits Enter in a field with the form's first button, whatever the field. Here it acts with the button
// of the field's own row, else with the form's primary one, else with none: a stray Enter must not discard or correct.
export function decidingButton(form, submitter) {
  const field = document.activeElement;
  if (!field?.matches("input") || !form.contains(field)) return submitter;
  return field.closest(".todo-field, .fold-row")?.querySelector("button") ?? form.querySelector("button.primary");
}
