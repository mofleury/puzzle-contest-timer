// Live views: every element with data-refresh-url gets the HTML fragment at that URL swapped in every
// data-refresh-seconds, then fires a "refreshed" event. A failed fetch keeps the old content and tries again later.
for (const element of document.querySelectorAll("[data-refresh-url]")) {
  const delayMs = Number(element.dataset.refreshSeconds) * 1000;
  const refresh = async () => {
    try {
      const response = await fetch(element.dataset.refreshUrl, { cache: "no-store" });
      if (response.ok) {
        const html = await response.text();
        element.innerHTML = html;
        element.dispatchEvent(new CustomEvent("refreshed"));
      }
    } catch {
      // Offline or the laptop is restarting: the old content stays until a fetch succeeds.
    }
    setTimeout(refresh, delayMs);
  };
  setTimeout(refresh, delayMs);
}
