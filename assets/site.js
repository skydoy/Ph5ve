// English lives in the HTML; each page defines LANGS = { pt:{...}, de:{...} }.
const EN = {};
document.querySelectorAll('[data-i18n]').forEach(el => EN[el.dataset.i18n] = el.innerHTML);
function setLang(l) {
  document.documentElement.lang = l;
  document.querySelectorAll('[data-lang]').forEach(b => b.setAttribute('aria-pressed', b.dataset.lang === l));
  document.querySelectorAll('[data-i18n]').forEach(el => el.innerHTML = (LANGS[l] || EN)[el.dataset.i18n] ?? EN[el.dataset.i18n]);
}
document.querySelectorAll('[data-lang]').forEach(b => b.addEventListener('click', () => {
  setLang(b.dataset.lang);
  try { localStorage.setItem('ph5ve_site_lang', b.dataset.lang); } catch {}
}));
let saved; try { saved = localStorage.getItem('ph5ve_site_lang'); } catch {}
const first = saved || navigator.language.slice(0, 2);
setLang(LANGS[first] ? first : 'en');
