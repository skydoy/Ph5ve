// Thank-you section, the same on every page that loads this file.
const THANKS={
  en:{th_title:'<span>Thank</span> you'},
  pt:{th_title:'<span>Obri</span>gado'},
  de:{th_title:'<span>Dan</span>ke'},
};
for(const l in THANKS) Object.assign(LANGS[l],THANKS[l]);
// Names link to GitHub once the profile is confirmed; the others stay plain text.
const GH={'KernelKatio':'Kernelkatio88','BreadJS':'BreadJS','ssstaris':'actuallyssstaris','OVERDRIVE':'cloudx99'};
const person=n=>GH[n]?`<a href="https://github.com/${GH[n]}">${n}</a>`:n;
document.querySelector('footer').insertAdjacentHTML('beforebegin',`<section id="thanks"><div class="wrap">
  <h2 data-i18n="th_title" data-html></h2>
  <ul class="names big">${['KernelKatio','BreadJS'].map(n=>`<li>${person(n)}</li>`).join('')}</ul>
  <ul class="names">${['OG ScriptKid','Snow Stone','ssstaris','RICHARD 7','R.','TFujiwara','OVERDRIVE'].map(n=>`<li>${person(n)}</li>`).join('')}</ul>
</div></section>`);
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
