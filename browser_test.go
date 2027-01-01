package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestProblem(t *testing.T) {
	p, err := identify(filepath.Join("abc350", "A"), "")
	if err != nil || p.id != "abc350_a" {
		t.Fatal(p, err)
	}
	if _, err := identify(filepath.Join("abc350", "A"), "../bad"); err == nil {
		t.Fatal("bad ID accepted")
	}
}

// Exercise the exact browser script with a fake form and no network.
func TestSubmission(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("requires Node.js")
	}
	js := `
 const assert=require("node:assert/strict");
 const location={origin:"https://atcoder.jp",pathname:"/contests/abc350/submit"};
 const window={userScreenName:"tester"};
 const form={
   querySelector: s=>s.includes("csrf_token")?{value:"mock"}:null,
   querySelectorAll: s=>s.includes("data.LanguageId")?[
     {text:"C# 13 (.NET Native AOT 9)",value:"1"},
     {text:"C# 13 (.NET 9)",value:"2"}]:[]
 };
 const document={querySelector: s=>s.includes("data.TaskScreenName")?{form,value:"abc350_a"}:null};
 const args={base:location.origin+"/contests/abc350",user:"tester",task:"abc350_a"};
 let calls=0;
 const fetch=async(url,options)=>{
   calls++;
   assert.equal(url,args.base+"/submit");
   assert.equal(options.method,"POST");
   assert.deepEqual(Object.fromEntries(options.body),{
     sourceCode:"// 日本語 & +",csrf_token:"mock","data.LanguageId":"2","data.TaskScreenName":"abc350_a"});
   return {ok:true,redirected:true,url:args.base+"/submissions/me"};
 };
 const send=` + submitJS + `;
 (async()=>{
   assert.equal((await send(args)).id,"2");
   args.language="2";args.source="// 日本語 & +";
   for (const diff of [{task:"abc350_b"},{user:"other"},{language:"1"}])
     await assert.rejects(send({...args,...diff}));
   assert.equal(calls,0);
   assert.equal((await send(args)).url,args.base+"/submissions/me");
   assert.equal(calls,1);
 })().catch(e=>{console.error(e);process.exitCode=1});
 `
	if out, err := exec.Command("node", "-e", js).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
}
