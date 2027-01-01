import {collect,insert} from './page.js';
const status = document.querySelector('#status');
const show = text => { status.textContent=text; };
async function start(){
  const [tab] = await chrome.tabs.query({active:true,currentWindow:true});
  if (!tab.url?.startsWith('https://atcoder.jp/contests/')) throw Error('AtCoderのコンテストページで開いてください。');
  const target = {tabId:tab.id};
  const [page] = await chrome.scripting.executeScript({target,func:collect});
  const req = page.result;
  if (!req || req.error) throw Error(req?.error||'ページを確認できませんでした。');
  const result = await chrome.runtime.sendNativeMessage('jp.gutti0.dotnet_compete',req);
  if (result.error) throw Error(result.error);
  if (req.kind!=='submit') return show(req.contest+' の '+req.problems.length+' 問をCLIに送信しました。保存結果はターミナルで確認してください。');
  if (!result.source) throw Error('ソースがありません。');
  const button = document.querySelector('button');
  button.hidden=false;
  button.onclick=async()=>{
    try {
      const [r]=await chrome.scripting.executeScript({target,world:'MAIN',func:insert,args:[req.contest,req.task,result.source]});
      if(r.result) return show('入力しました。内容を確認し、AtCoderで提出してください。');
    } catch {}
    show('問題・言語・下書きを確認し、必要なら手動で貼り付けてください。');
  };
  try {
    await navigator.clipboard.writeText(result.source);
    show(req.task+' のコードをコピーしました。C#を選んで貼り付けるか、下のボタンで入力してください。提出は手動です。');
  } catch {
    const text=document.querySelector('textarea');
    text.value=result.source; text.hidden=false;
    show('C#を選択して入力するか、下のコードをコピーしてください。提出は手動です。');
  }
}
start().catch(e=>show(e.message));
