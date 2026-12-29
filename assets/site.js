function setLang(l){
  localStorage.setItem('ph5ve_site_lang',l);
  document.documentElement.lang=l;
  document.querySelectorAll('[data-langbtn]').forEach(a=>a.classList.toggle('on',a.dataset.langbtn===l));
  document.querySelectorAll('[data-i18n]').forEach(el=>{
    const k=el.getAttribute('data-i18n');
    const v=(LANGS[l]&&LANGS[l][k])||(LANGS.en[k]);
    if(v!==undefined){ if(el.hasAttribute('data-html')) el.innerHTML=v; else el.textContent=v; }
  });
}
document.addEventListener('DOMContentLoaded',()=>setLang(localStorage.getItem('ph5ve_site_lang')||(LANGS[navigator.language.slice(0,2)]?navigator.language.slice(0,2):'en')));
