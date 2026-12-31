// The language of the page. German is the language of the source; the other languages translate the German texts as
// they appear on the page (web/i18n/<lang>.js), so that the code keeps one language. Texts that code puts together match
// by pattern: {0}, {1} in a dictionary entry stand for whatever is there, and that part is translated too.
(function () {
  const LANGS = { de: 'Deutsch', en: 'English', es: 'Español', fr: 'Français', it: 'Italiano', nl: 'Nederlands', zh: '中文' };
  let saved = 'auto';
  try { saved = localStorage.getItem('ugreen-lang') || 'auto'; } catch (e) { /* private mode */ }
  const browser = String(navigator.language || 'de').slice(0, 2).toLowerCase();
  const lang = LANGS[saved] ? saved : LANGS[browser] ? browser : 'en';
  window.UncLang = { lang, saved, langs: LANGS, set(v) { try { localStorage.setItem('ugreen-lang', v); } catch (e) { return; } location.reload(); } };
  window.UGREEN_NAS_LANG = lang; // the parts taken from the Unraid plugin
  document.documentElement.lang = lang;

  const exact = new Map(), patterns = [];
  function compile(dict) {
    for (const [de, to] of Object.entries(dict || {})) {
      if (!/\{\d+\}/.test(de)) { exact.set(de, to); continue; }
      const literal = de.replace(/\{\d+\}/g, '');
      if (literal.replace(/[^\p{L}]/gu, '').length < 2) continue; // too little to recognise it by
      const order = [];
      const re = new RegExp('^' + de.split(/(\{\d+\})/).map((p) => {
        const m = /^\{(\d+)\}$/.exec(p);
        if (m) { order.push(m[1]); return '([\\s\\S]*?)'; }
        return p.replace(/[.*+?^$|()[\]\\{}]/g, '\\$&');
      }).join('') + '$');
      patterns.push({ re, order, to, weight: literal.length });
    }
    patterns.sort((a, b) => b.weight - a.weight);
  }
  function tr(text, depth) {
    const core = String(text).trim().replace(/\s+/g, ' ');
    if (!core || (depth || 0) > 2) return text;
    let out = exact.get(core);
    if (out === undefined) {
      for (const p of patterns) {
        const m = p.re.exec(core);
        if (m) { out = p.to.replace(/\{(\d+)\}/g, (_, i) => tr(m[p.order.indexOf(i) + 1] || '', (depth || 0) + 1)); break; }
      }
    }
    return out === undefined ? text : String(text).match(/^\s*/)[0] + out + String(text).match(/\s*$/)[0];
  }
  window.UncLang.tr = tr;
  if (lang === 'de') return;

  const ATTRS = ['title', 'aria-label', 'placeholder'];
  const SKIP = 'script, style, code, textarea, [data-no-i18n]';
  function textNode(n) {
    if (n.parentElement && n.parentElement.closest(SKIP)) return;
    const to = tr(n.nodeValue);
    if (to !== n.nodeValue) n.nodeValue = to;
  }
  function attributes(el) {
    for (const a of ATTRS) {
      const v = el.getAttribute(a);
      if (v) { const to = tr(v); if (to !== v) el.setAttribute(a, to); }
    }
  }
  function walk(node) {
    if (node.nodeType === 3) { textNode(node); return; }
    if (node.nodeType !== 1 || node.matches('script, style')) return;
    attributes(node);
    for (const c of node.childNodes) walk(c);
  }
  compile((window.UncDict || {})[lang]);
  new MutationObserver((list) => {
    for (const m of list) {
      if (m.type === 'characterData') textNode(m.target);
      else if (m.type === 'attributes') attributes(m.target);
      else for (const n of m.addedNodes) walk(n);
    }
  }).observe(document.documentElement, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRS });
  for (const name of ['confirm', 'alert']) {
    const orig = window[name].bind(window);
    window[name] = (msg) => orig(tr(msg));
  }
})();
