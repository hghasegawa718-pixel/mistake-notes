const noteslist=document.querySelector(".notes-list");
const form=document.querySelector("form");
const inputtitle=document.querySelector("#inputtitle");
const inputtopic=document.querySelector("#inputtopic");
const submit=document.querySelector(".submit");
const success=document.querySelector(".success");
const fail=document.querySelector(".fail");
const status=document.querySelector(".list-status");
async function loadData(){
    try{
let response;
status.textContent="加载中";
        try{
response=await fetch("http://127.0.0.1:8081/api/notes")
        } catch {
            throw new Error("未能连接到服务");
        }
if(!response.ok){
    throw new Error(response.status);
}
const notes=await response.json();
renderNotes(notes);
console.log(notes);
return true;
    } catch (err){
    status.textContent="加载失败";
        console.error("错题加载失败原因:",err);
        return false;
    }
}

function renderNotes(notes){
        noteslist.textContent="";
if(notes.length===0){
    status.textContent="暂无错题";
    return;
}
status.textContent="";
notes.forEach((val) =>{
const card=document.createElement("li");
card.className="card";
const title=document.createElement("span");
const topic=document.createElement("span");
title.textContent=`${val.title}`;
topic.textContent=`${val.topic}`
card.append(title,topic);
noteslist.append(card);
})
}

loadData();

  let saving=false;
async function submitNotes(sub){
            sub.preventDefault();
        if(saving) return;
    saving=true;
    submit.textContent="正在保存中";
    submit.disabled=true;
    success.textContent="";
    fail.textContent="";
const title=inputtitle.value;
const topic=inputtopic.value;
    try {
        let response;
        try{
response=await fetch("http://127.0.0.1:8081/api/notes",{
    method:"POST",
    headers:{
"Content-Type":"application/json"
    },
    body:JSON.stringify({title:title,topic:topic})
})
        } catch {
            throw new Error("未能连接到服务");
        }
if(!response.ok){
    inputtitle.focus();
    throw new Error(response.status);
}
inputtitle.value="";
inputtopic.value="";
success.textContent="保存成功!";
const refreshed=await loadData();
if (!refreshed) success.textContent="已保存,列表刷新失败";
    }
catch (err){
    fail.textContent=err.message;
    console.error("保存错误原因：",err);
} finally{
    saving=false;
submit.textContent="保存";
submit.disabled=false;
}
}
form.addEventListener("submit",submitNotes);
