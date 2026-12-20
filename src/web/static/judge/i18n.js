// The judge page's words and formats. The page embeds the `judge.*` keys of both languages from the app's
// translation files; texts fill named placeholders such as {number}.

export const langs = ["fr", "en"];

export function makeTexts(all, lang) {
  const texts = all[lang] ?? all.fr;
  const t = (key, params = {}) => {
    const text = texts[`judge.${key}`];
    if (text === undefined) {
      console.error(`no translation for judge.${key} in ${lang}`);
      return key;
    }
    return text.replace(/\{([a-z_]+)\}/g, (whole, name) => (name in params ? String(params[name]) : whole));
  };
  // French uses the singular for 0 and 1, English for 1 only.
  const singular = n => (lang === "fr" ? n <= 1 : n === 1);
  const tn = (key, n, params = {}) => t(`${key}_${singular(n) ? "one" : "other"}`, { n, ...params });
  return { lang, t, tn };
}

const two = n => String(n).padStart(2, "0");

export function timeOfDay(ms) {
  const d = new Date(ms);
  return `${two(d.getHours())}:${two(d.getMinutes())}:${two(d.getSeconds())}`;
}

export function duration(totalSeconds) {
  const s = Math.max(0, Math.floor(totalSeconds));
  const h = Math.floor(s / 3600);
  const m = Math.floor(s / 60) % 60;
  return h ? `${h}:${two(m)}:${two(s % 60)}` : `${m}:${two(s % 60)}`;
}

export function esc(text) {
  return String(text).replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
