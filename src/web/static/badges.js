// The badges laid out on the paper chosen, as they print. The paper is the laptop's choice, not the contest's: it is
// kept in this browser.

const storageKey = "badge-paper";
const tallLabelRatio = 0.7;

const sheets = document.getElementById("badge-sheets");
if (sheets) {
  const paper = document.getElementById("badge-paper");
  const first = document.getElementById("badge-first");
  const lines = document.getElementById("badge-lines");
  const cards = [...sheets.querySelectorAll(".badge")];
  const chosen = () => paper.selectedOptions[0].dataset;
  const isPlain = () => paper.value === "plain";

  const layOut = () => {
    const { width, height, columns, rows, columnGap, rowGap } = chosen();
    const perPage = columns * rows;
    first.max = perPage;
    const asked = Math.trunc(Number(first.value)) || 1;
    const skipped = isPlain() ? 0 : Math.min(Math.max(asked, 1), perPage) - 1;
    const cells = [...Array.from({ length: skipped }, () => document.createElement("div")), ...cards];
    const pages = [];
    for (let start = 0; start < cells.length; start += perPage) {
      const page = document.createElement("div");
      page.className = "badge-sheet";
      page.classList.toggle("badge-sheet-tall-labels", height / width >= tallLabelRatio);
      page.style.gridTemplate = `repeat(${rows}, ${height}mm) / repeat(${columns}, ${width}mm)`;
      page.style.setProperty("--label-width", `${width}mm`);
      page.style.setProperty("--label-height", `${height}mm`);
      page.style.gap = `${rowGap}mm ${columnGap}mm`;
      page.append(...cells.slice(start, start + perPage));
      pages.push(page);
    }
    sheets.replaceChildren(...pages);
    sheets.classList.toggle("badge-cutting-lines", lines.checked);
    document.getElementById("badge-first-field").hidden = isPlain();
    document.getElementById("badge-labels-hint").hidden = isPlain();
  };
  const remember = () => localStorage.setItem(storageKey, JSON.stringify({ paper: paper.value, lines: lines.checked }));

  const saved = JSON.parse(localStorage.getItem(storageKey) || "null");
  const known = saved && [...paper.options].some((option) => option.value === saved.paper);
  paper.value = known ? saved.paper : "plain";
  lines.checked = known ? saved.lines : chosen().lines === "true";
  first.value = 1;

  paper.addEventListener("change", () => {
    lines.checked = chosen().lines === "true";
    first.value = 1;
    remember();
    layOut();
  });
  lines.addEventListener("change", () => {
    remember();
    layOut();
  });
  first.addEventListener("input", layOut);
  first.addEventListener("change", () => {
    first.value = Math.min(Math.max(Math.trunc(Number(first.value)) || 1, 1), Number(first.max));
  });
  layOut();

  document.querySelector("[data-print]")?.addEventListener("click", () => window.print());

  // Alone on the page while it prints: the team page around it would add pages of its own.
  document.querySelector("[data-print-badge]")?.addEventListener("click", () => {
    const place = document.createComment("");
    sheets.replaceWith(place);
    document.body.append(sheets);
    document.body.classList.add("print-one");
    window.addEventListener(
      "afterprint",
      () => {
        document.body.classList.remove("print-one");
        place.replaceWith(sheets);
      },
      { once: true },
    );
    window.print();
  });
}
