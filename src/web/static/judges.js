// Judges and devices: buttons open their dialog; a route button shows its route's QR code and hides the others of
// the same dialog, so one code is on screen at a time (a phone camera picks up the first code it sees).

document.addEventListener("click", (event) => {
  const opener = event.target.closest("[data-open-dialog]");
  if (opener) {
    document.getElementById(opener.dataset.openDialog)?.showModal();
    return;
  }
  const route = event.target.closest("button[data-route]");
  if (route) {
    const scope = route.closest("dialog") ?? document;
    for (const button of scope.querySelectorAll("button[data-route]")) {
      button.setAttribute("aria-pressed", String(button === route));
    }
    for (const code of scope.querySelectorAll("figure[data-route]")) {
      code.hidden = code.dataset.route !== route.dataset.route;
    }
  }
});

// The shared refresh script leaves a part alone while it holds the focus, and a closed dialog gives the focus back
// to the button that opened it.
document.addEventListener("close", () => document.activeElement?.blur(), true);

document.querySelector("dialog[data-open-on-load]")?.showModal();
