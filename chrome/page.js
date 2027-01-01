// Injected only into the tab selected by the user. Return sample text, never page HTML.
export async function collect() {
  const match = /^\/contests\/([\w-]+)\/(tasks|submit)(?:\/([\w-]+))?\/?$/.exec(location.pathname);
  if (location.origin !== 'https://atcoder.jp' || !match) return {error:'AtCoderの問題一覧・問題・提出ページを開いてください。'};
  const [,contest,view,task] = match;
  if (view === 'submit') {
    const selected = document.querySelector('[name="data.TaskScreenName"]')?.value;
    if (!selected) return {error:'提出フォームで問題を選択してください。'};
    return {kind:'submit',contest,task:selected};
  }
  function samples(root) {
    const files = {};
    for (const h of root.querySelectorAll('h3')) {
      const m = /^(入力例|出力例|Sample Input|Sample Output)\s*(\d+)$/.exec(h.textContent.trim());
      if (!m) continue;
      let pre = h.nextElementSibling;
      while (pre && !['PRE','H3'].includes(pre.tagName)) pre = pre.nextElementSibling;
      if (pre?.tagName !== 'PRE') continue;
      const copy = pre.cloneNode(true);
      copy.querySelectorAll('br').forEach(br => br.replaceWith('\n'));
      files[m[2]+(/入力|Input/.test(m[1])?'.in':'.out')] = copy.textContent;
    }
    return files;
  }
  if (task) {
    const root = document.querySelector('#task-statement');
    if (!root) return {error:'問題文を表示してから再試行してください。'};
    return {kind:'fetch',contest,task,problems:[{label:'A',id:task,samples:samples(root)}]};
  }
  const links = new Map();
  const prefix = '/contests/'+contest+'/tasks/';
  for (const a of document.querySelectorAll('td:first-child a[href]')) {
    const label = a.textContent.trim();
    if (a.pathname.startsWith(prefix) && /^[A-Z][A-Z0-9_-]{0,15}$/.test(label))
      links.set(label,a.pathname.slice(prefix.length));
  }
  if (!links.size) return {error:'問題一覧を表示してから再試行してください。'};
  const res = await fetch('/contests/'+contest+'/tasks_print?lang=ja',{mode:'same-origin',redirect:'error'});
  if (!res.ok) return {error:'全問題ページを取得できません。ログイン・参加登録を確認してください。'};
  const doc = new DOMParser().parseFromString(await res.text(),'text/html');
  const sections = new Map();
  let label;
  for (const n of doc.querySelectorAll('.h2, [id="task-statement"]')) {
    if (n.classList.contains('h2')) label = n.textContent.trim().split(' - ')[0];
    else if (label) sections.set(label,samples(n));
  }
  const problems = [...links].map(([label,id])=>({label,id,samples:sections.get(label)||{}}));
  if (!sections.size) return {error:'全問題ページを確認できません。通常のChromeで認証を完了してください。'};
  return {kind:'new',contest,task:'',problems};
}

// Explicit second click. No submission, language changes or replacement of drafts.
export function insert(contest,task,source) {
  if (location.origin!=='https://atcoder.jp' || location.pathname!=='/contests/'+contest+'/submit' ||
      document.querySelector('[name="data.TaskScreenName"]')?.value!==task) return false;
  const lang = [...document.querySelectorAll('select[name="data.LanguageId"], #select-lang select')]
    .find(el=>el.getClientRects().length && !el.disabled);
  if (!/^C#\s/.test(lang?.selectedOptions[0]?.text.trim()||'')) return false;
  const cm = document.querySelector('.CodeMirror')?.CodeMirror;
  const ace = document.querySelector('.ace_editor')?.env?.editor;
  const editor = cm || ace;
  if (editor && editor.getValue()==='') {
    editor.setValue(source);
    return editor.getValue().trim()===source.trim();
  }
  const box = document.querySelector('textarea[name="sourceCode"]');
  if (!box?.getClientRects().length || box.value || box.readOnly || box.disabled) return false;
  box.value=source;
  box.dispatchEvent(new Event('input',{bubbles:true}));
  return true;
}
