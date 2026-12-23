'use strict';
const $=id=>document.getElementById(id);
function el(tag,text,cls){
 const n=document.createElement(tag);
 if(text!==undefined)n.textContent=text;
 if(cls)n.className=cls;
 return n;
}
function button(text,action,cls){
 const b=el('button',text,cls);b.type='button';b.onclick=action;return b;
}
function message(text=''){
 const n=$('notice');n.hidden=!text;n.textContent=text;
}
function guarded(action){
 return async function(...args){
  message();
  try{await action(...args)}catch(e){message(e.message)}
 };
}
function show(id){
 for(const n of document.querySelectorAll('main>section'))n.hidden=n.id!==id;
 for(const b of document.querySelectorAll('nav button'))b.classList.toggle('active',b.dataset.goto===id);
 message();window.scrollTo(0,0);
}
document.querySelectorAll('[data-goto]').forEach(b=>b.onclick=()=>show(b.dataset.goto));
async function api(operation,input={}){
 const r=await fetch('/edit',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({...input,Operation:operation})});
 if(!r.ok)throw Error((await r.text()).trim());
 return operation==='export'?r.blob():r.json();
}
function download(blob,name){
 const a=el('a');a.href=URL.createObjectURL(blob);a.download=name;
 document.body.append(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(a.href),15000);
}
function readFile(f){
 if(!f||f.size<1||f.size>2097152)throw Error('文件为空或超过 2 MiB');
 return new Promise((resolve,reject)=>{
  const r=new FileReader();r.onload=()=>resolve(r.result.split(',')[1]);
  r.onerror=()=>reject(Error('文件读取失败'));r.readAsDataURL(f);
 });
}
function choose(input,action){
 input.onchange=guarded(async()=>{
  const f=input.files[0];input.value='';
  if(f)await action(f,await readFile(f));
 });
}
function pager(node,page,n,set,text){
 node.replaceChildren(el('span',text));
 if(n<=1)return;
 const p=button('上一页',()=>set(page-1)),next=button('下一页',()=>set(page+1));
 p.disabled=page<=0;next.disabled=page>=n-1;
 const box=el('div',undefined,'buttons');box.append(p,el('span',(page+1)+' / '+n),next);node.append(box);
}
function number(value,title,min,max){
 const x=el('input');x.type='number';x.value=value;x.step=1;x.required=true;
 x.setAttribute('aria-label',title);
 if(min!=null)x.min=min;
 if(max!=null)x.max=max;
 return x;
}
function checked(value,title){
 const x=el('input');x.type='checkbox';x.checked=!!value;x.setAttribute('aria-label',title);return x;
}
function pick(options,value,title){
 const x=el('select');x.setAttribute('aria-label',title);
 for(let [v,label] of options)x.add(new Option(label,v));
 x.value=String(value);return x;
}
function table(labels){
 const t=el('table'),head=el('thead'),tr=el('tr');
 for(const s of labels)tr.append(el('th',s));
 head.append(tr);t.append(head);return t;
}
function row(t,values){
 const tr=el('tr');
 for(const v of values){
  const c=el('td');if(v instanceof Node)c.append(v);else c.textContent=v;
  tr.append(c);
 }
 t.append(tr);return tr;
}
const size=obj=>Object.keys(obj).length;
let doc={},delta={},items=[],index=new Map(),groups=[],hints={},cat='',group='',page=0,changed=false,found=null,searchID=0,openID=0;
let planDoc={},planDelta={},planName='核心默认';
function invalidate(){
 $('sample').textContent='';clearResults();
}
function remember(){
 if(!doc.INI){planDoc=doc;planDelta=delta;planName=$('source').textContent}
 else{planDoc={};planDelta={};planName='随包核心方案（个性表单独编辑）'}
 $('scenarioSource').textContent='计算所用方案　'+planName+'　·　含 '+size(planDelta)+' 项待导出改动';
}
async function load(d,name){
 if(size(delta)&&!confirm('打开其他文件会丢弃本页未导出的改动。继续吗？'))return;
 const seq=++openID;
 const info=await api(d.INI?'open':'panel',{...d,View:{Height:innerHeight}});
 if(seq!==openID)return;
 ++searchID;
 doc=d;delta={};changed=false;found=null;page=0;
 items=d.INI?info:info.Items;index=new Map(items.map(x=>[x.id,x]));
 hints=info.Hints||{};groups=info.Groups||[];
 if(d.INI){
  for(const key of new Set(items.map(p=>p.section))){
   const lines=items.filter(p=>p.section===key);
   groups.push({Category:lines[0].category,Section:key,Subtitle:'只调整已绑定效果的数值。个性、槽位和条件保持不变。',Pages:[lines.map(p=>p.id)]});
  }
 }
 cat=groups[0]?.Category||'';group=groups[0]?.Section||'';
 $('search').value='';$('save').disabled=false;$('simple').hidden=!!d.INI;
 $('source').textContent=name+'　·　'+items.length+' 项';
 remember();invalidate();render();
}
function stats(){
 $('stats').textContent='已改 '+size(delta)+' 项';
 $('changed').textContent=changed?'返回分组':'只看改动';
 $('clear').disabled=!size(delta);
}
function resetFilter(){
 ++searchID;found=null;changed=false;page=0;$('search').value='';
}
function setGroup(category,section){
 resetFilter();cat=category;group=section;message();render();
}
function card(x){
 const h=hints[x.id]||{},title=h.Label||x.label;
 const node=el('article',undefined,'item'),left=el('div'),name=el('strong',title,'name');
 const locked=x.apply_mode==='fixed',bool=x.type==='bool';
 const current=()=>Object.hasOwn(delta,x.id)?delta[x.id]:x.current;
 const showValue=v=>bool?(!!v!==!!h.Reverse?'启用':'关闭'):h.Choices?.[v]||String(v)+(x.unit||'');
 left.append(name);
 if(locked)left.append(el('small','固定'));
 if(found!==null||changed)left.append(el('small',x.category+' / '+x.section));
 const limit=!bool&&x.min!=null&&x.max!=null?'　范围 '+x.min+' ～ '+x.max:'';
 left.append(el('div','打开时 '+showValue(x.current)+limit,'hint'));
 const detail=el('details');detail.append(el('summary','说明与参数 ID'));
 if(x.description)detail.append(el('p',x.description));
 detail.append(el('p',x.id));left.append(detail);
 const r=el('div',undefined,'control');
 let inp;
 if(bool)inp=pick([[!h.Reverse,'启用'],[!!h.Reverse,'关闭']],current(),title);
 else if(h.Choices&&size(h.Choices)===x.max-x.min+1)inp=pick(Object.entries(h.Choices),current(),title);
 else inp=number(current()??'',title,x.min,x.max);
 inp.disabled=locked;
 function change(){
  const v=bool?inp.value==='true':inp.value===''?null:Number(inp.value);
  if(v===x.current)delete delta[x.id];else delta[x.id]=v;
  node.classList.toggle('changed',v!==x.current);
  message();stats();remember();invalidate();
 }
 function nudge(sign){
  const step=h.Step||1;
  inp.value=Math.max(x.min??-2147483648,Math.min(x.max??2147483647,Number(inp.value)+sign*step));change();
 }
 inp.oninput=change;
 if(inp.type==='number'&&!locked)r.append(button('−',()=>nudge(-1),'action'));
 r.append(inp);
 if(inp.type==='number'&&!locked)r.append(button('＋',()=>nudge(1),'action'));
 const undo=button('还原',()=>{inp.value=x.current;change();if(changed)render()},'restore');
 undo.disabled=locked;r.append(undo);
 node.classList.toggle('changed',Object.hasOwn(delta,x.id));
 node.append(left,r);return node;
}
function render(){
 const cats=$('categories'),chips=$('groups'),box=$('cards');
 cats.replaceChildren();chips.replaceChildren();box.replaceChildren();
 const filter=found!==null||changed;
 for(const key of new Set(groups.map(g=>g.Category))){
  const b=button(key,()=>setGroup(key,groups.find(g=>g.Category===key).Section),'cat');
  b.append(el('span',items.filter(x=>x.category===key).length));
  b.classList.toggle('active',cat===key&&!filter);cats.append(b);
 }
 let ids=[],total=0,n=1;
 if(filter){
  const matches=found===null?items.map(x=>x.id):found;
  const subset=matches.filter(key=>!changed||Object.hasOwn(delta,key));
  total=subset.length;n=Math.ceil(total/12);page=Math.min(page,Math.max(n-1,0));
  ids=subset.slice(page*12,page*12+12);
  $('title').textContent=(changed?'待导出改动':'搜索结果')+'　·　'+total+' 项';
  $('sub').textContent='已跨分类筛选。点左侧分类或清空搜索可返回分组。';
 }else{
  const section=groups.find(g=>g.Category===cat&&g.Section===group);
  $('title').textContent=cat||'未找到可编辑项目';$('sub').textContent=section?.Subtitle||'';
  for(const g of groups.filter(g=>g.Category===cat)){
   chips.append(button(g.Section,()=>setGroup(cat,g.Section),g.Section===group?'active':''));
  }
  n=section?.Pages.length||1;ids=section?.Pages[page]||[];
  total=section?.Pages.flat().length||0;
 }
 for(const id of ids)box.append(card(index.get(id)));
 if(!ids.length)box.append(el('p',changed?'还没有改动。':'没有匹配项。','empty'));
 stats();pager($('pages'),page,n,i=>{page=i;render()},(filter?'筛选结果':group)+'　·　共 '+total+' 项');
}
let timer;
$('search').oninput=()=>{
 const q=$('search').value.trim(),seq=++searchID;page=0;
 clearTimeout(timer);
 if(!q){found=null;render();return}
 timer=setTimeout(guarded(async()=>{
  const result=doc.INI?items.filter(x=>[x.id,x.section,x.label,x.description].join(' ').toLowerCase().includes(q.toLowerCase())).map(x=>x.id):await api('find',{...doc,View:{Query:q}});
  if(seq===searchID){found=result;page=0;render()}
 }),145);
};
$('changed').onclick=()=>{changed=!changed;page=0;render()};
$('clear').onclick=()=>{if(size(delta)&&!confirm('撤销全部方案改动？'))return;delta={};changed=false;remember();invalidate();message();render()};
$('base').onclick=guarded(()=>load({},'随包核心方案'));
$('full').onclick=guarded(()=>load({WithUI:true},'随包核心、界面与天气'));
$('open').onclick=()=>$('file').click();
choose($('file'),(f,File)=>load({File,INI:/\.ini$/i.test(f.name)},f.name));
$('save').onclick=guarded(async()=>{
 const data=await api('export',{...doc,Changes:delta});
 download(data,doc.INI?'CKY_personality_effects-edited.ini':'QXC-3.17-edited.ckyai');
});

// 剧本表与方案互相独立，所有改动用“编号.列名”定位。
let sheet,original='',fileStem='',edits={},selected=new Set(),csvPage=0,review=false,seqSheet=0;
const field=() => sheet.Fields[Number($('column').value)];
const keyFor=(r,f)=>r[0]+'.'+f.Name;
function valueAt(r,f){
 const id=keyFor(r,f);
 return Object.hasOwn(edits,id)?edits[id]:Number(r[2+sheet.Fields.indexOf(f)]);
}
function validateCSV(){
 for(const [key,v] of Object.entries(edits)){
  const f=sheet.Fields.find(x=>x.Name===key.slice(key.indexOf('.')+1));
  if(!Number.isInteger(v)||v<f.Min||v>f.Max)throw Error(key+' 需要 '+f.Min+' 至 '+f.Max+' 之间的整数。可在“核对改动”中修正。');
 }
}
function put(r,f,v){
 const key=keyFor(r,f);
 if(v===Number(r[2+sheet.Fields.indexOf(f)]))delete edits[key];else edits[key]=v;
}
function csvCount(){
 $('sheetStats').textContent='已选 '+selected.size+' 行　·　改动 '+size(edits)+' 格';
 $('saveSheet').disabled=!size(edits);$('undoCSV').disabled=!size(edits);
 $('applyBatch').disabled=!selected.size;
 $('transfer').disabled=!selected.size||selected.size>12;
}
function sheetRows(){
 const q=$('lookup').value.trim().toLowerCase();
 return sheet.Rows.filter(r=>!q||q===r[0]||r[1].toLowerCase().includes(q));
}
const currentRows=()=>sheetRows().slice(csvPage*12,csvPage*12+12);
function drawCSV(){
 const f=field();
 const list=review?Object.keys(edits).map(key=>{
  const i=key.indexOf('.');return [sheet.Rows[Number(key.slice(0,i))-1],sheet.Fields.find(x=>x.Name===key.slice(i+1))];
 }).sort((a,b)=>Number(a[0][0])-Number(b[0][0])):sheetRows().map(r=>[r,f]);
 const n=Math.ceil(list.length/12);csvPage=Math.min(csvPage,Math.max(n-1,0));
 const t=table(['选中','编号','名称','数值列','原值','新值','操作']);
 for(const [r,col] of list.slice(csvPage*12,csvPage*12+12)){
  const key=keyFor(r,col),old=r[2+sheet.Fields.indexOf(col)];
  const x=number(valueAt(r,col)??'',key,col.Min,col.Max);
  const cb=checked(selected.has(r[0]),'选择第 '+r[0]+' 行');
  cb.onchange=()=>{if(cb.checked)selected.add(r[0]);else selected.delete(r[0]);csvCount()};
  const undo=button('还原',()=>{delete edits[key];drawCSV()},'weak');
  const tr=row(t,[cb,r[0],r[1],col.Name,old,x,undo]);
  tr.classList.toggle('changed',Object.hasOwn(edits,key));
  x.oninput=()=>{
   put(r,col,x.value===''?null:Number(x.value));
   tr.classList.toggle('changed',Object.hasOwn(edits,key));message();csvCount();
  };
 }
 $('grid').replaceChildren(list.length?t:el('p',review?'还没有改动。':'未找到记录。','empty'));
 $('review').textContent=review?'返回原表':'核对改动';
 $('batch').hidden=review;$('lookup').disabled=$('column').disabled=review;
 $('sheetHint').textContent=review?'同一行的多处改动会分别列出。':f.Name+'　·　允许整数 '+f.Min+' 至 '+f.Max+'。仅校验编辑器格式，请自行核对游戏中的合理范围。';
 pager($('csvPages'),csvPage,n,i=>{csvPage=i;drawCSV()},'共 '+list.length+(review?' 处改动':' 行'));
 csvCount();
}
$('openSheet').onclick=()=>$('csvfile').click();
choose($('csvfile'),async(f,File)=>{
 if(!/\.csv$/i.test(f.name))throw Error('请选择 .csv 文件');
 const seq=++seqSheet;
 const data=await api('open',{CSV:true,File});
 if(seq!==seqSheet||size(edits)&&!confirm('打开新表会丢弃当前表的改动。继续吗？'))return;
 sheet=data;original=File;fileStem=f.name.slice(0,-4);csvPage=0;edits={};selected.clear();review=false;
 $('sheetIntro').hidden=true;$('sheetEditor').hidden=false;$('lookup').value='';
 $('sheetName').textContent=sheet.Title+'　·　'+f.name+'　·　'+sheet.Fields.length+' 个可改列';
 $('column').replaceChildren(...sheet.Fields.map((f,i)=>new Option(f.Name,i)));
 $('transfer').hidden=!sheet.Fields.some(f=>f.Name==='统率');
 drawCSV();
});
$('lookup').oninput=()=>{csvPage=0;drawCSV()};
$('column').onchange=()=>{message();drawCSV()};
$('markPage').onclick=()=>{for(const r of currentRows())selected.add(r[0]);drawCSV()};
$('unmark').onclick=()=>{selected.clear();drawCSV()};
$('applyBatch').onclick=guarded(()=>{
 if(!$('batchValue').reportValidity())return;
 const change=Number($('batchValue').value),f=field(),proposals=[];
 for(const id of selected){
  const r=sheet.Rows[Number(id)-1],old=valueAt(r,f);
  const v=$('method').value==='add'?(old===null?NaN:old+change):change;
  if(!Number.isInteger(v)||v<f.Min||v>f.Max)throw Error('第 '+id+' 行将超出范围，本次批量修改未应用。');
  proposals.push([r,v]);
 }
 for(const [r,v] of proposals)put(r,f,v);
 drawCSV();
});
$('review').onclick=()=>{review=!review;csvPage=0;drawCSV()};
$('undoCSV').onclick=()=>{if(!confirm('撤销当前表的全部改动？'))return;edits={};review=false;drawCSV();message()};
$('saveSheet').onclick=guarded(async()=>{
 validateCSV();
 const name=fileStem+'-增量.csv';
 const data=await api('export',{CSV:true,File:original,Changes:edits});download(data,name);
});
$('transfer').onclick=guarded(()=>{
 validateCSV();
 if(!selected.size||selected.size>12)throw Error('请选中 1 至 12 名武将');
 const candidates=[];
 for(const id of selected){
  const r=sheet.Rows[Number(id)-1],get=name=>valueAt(r,sheet.Fields.find(f=>f.Name===name));
  const born=get('生年');
  candidates.push({ID:Number(id),Born:born>=1&&born<=349?born:0,Leadership:get('统率'),Strength:get('武力'),Intelligence:get('智力'),Politics:get('政治'),Charm:get('魅力'),Merit:0});
 }
 if(!confirm('用选中武将替换试算名单？只带入编号、生年和五项能力，现任编号、功绩和岗位标记清零。'))return;
 study.Candidates=candidates;study.City.RecruitID=0;study.City.TrainingID=0;study.Year=0;
 makeStudy('名单来自 '+fileStem+'。请自行核对在职资格、功绩和个性。把年份改成剧本当前年份可试算年龄。');
 show('decisions');
});

const basic={Ability:['战法能力',97,0,1000],Control:['控制力',80,0,500],Cities:['直辖城数',13,0,51],Rank:['爵位序号',9,1,10],Current:['本城兵力',20000],Total:['势力兵力',140000],Capacity:['本城上限',80000],Days:['拒绝后天数',30],Distance:['最近敌距',8,-1,500],Fight:['已交战',false],Army:['与敌军交战',false],Fort:['与城关交战',false],Target:['目标为敌城关',false]};
const quickInputs={};
for(const [key,[label,v,min=0,max=500000000]] of Object.entries(basic)){
 const l=el('label',label),inp=typeof v==='boolean'?checked(v,label):number(v,label,min,max);
 quickInputs[key]=inp;inp.oninput=()=>$('sample').textContent='';l.append(inp);$('basic').append(l);
}
$('quick').onclick=guarded(async()=>{
 const Example={};
 for(const [key,x] of Object.entries(quickInputs)){
  if(!x.reportValidity())return;
  Example[key]=x.type==='checkbox'?x.checked:Number(x.value);
 }
 const result=await api('preview',{...doc,Changes:delta,Example});
 $('sample').textContent=Object.entries(result).map(([k,v])=>k+'　'+v).join('\n');
});
let study,sample,studyRevision=0;
function clearResults(){
 studyRevision++;
 for(const id of ['posts','budget','deal','support'])$(id).textContent='';
}
function control(obj,key,title,min=0,max=255,choices){
 const x=choices?pick(choices,obj[key],title):typeof obj[key]==='boolean'?checked(obj[key],title):number(obj[key]??0,title,min,max);
 x.oninput=()=>{
  obj[key]=x.type==='checkbox'?x.checked:Number(x.value);
  message();clearResults();
 };
 return x;
}
function fieldBox(node,obj,key,title,min,max,choices){
 const label=el('label',title);label.append(control(obj,key,title,min,max,choices));$(node).append(label);
}
const columns=[
 ['ID','编号',1,6000],['Born','生年',0,349],['Leadership','统率'],['Strength','武力'],['Intelligence','智力'],['Politics','政治'],['Charm','魅力'],
 ['Merit','功绩',-32768,32767],['RecruitTrait','募兵个性'],['TrainingTrait','训练个性'],['Areas','负责区域',0,500],['Extra','额外',0,499]
];
function roster(){
 const t=table(columns.map(a=>a[1]).concat('操作'));
 study.Candidates.forEach((p,i)=>{
  p.RecruitTrait??=false;p.TrainingTrait??=false;
  const cells=columns.map(([k,label,lo,hi])=>control(p,k,'候选 '+(i+1)+' '+label,lo,hi));
  const remove=button('移除',()=>{
   study.Candidates.splice(i,1);
   for(const k of ['RecruitID','TrainingID'])if(study.City[k]===p.ID)study.City[k]=0;
   makeStudy($('officerNote').textContent);
  },'weak');remove.disabled=study.Candidates.length===1;
  row(t,[...cells,remove]);
 });
 $('addOfficer').disabled=study.Candidates.length>=12;$('roster').replaceChildren(t);
}
$('addOfficer').onclick=()=>{
 let id=1;while(study.Candidates.some(p=>p.ID===id))id++;
 study.Candidates.push({ID:id,Merit:0});roster();clearResults();
};
function makeStudy(note){
 $('officerNote').textContent=note;
 clearResults();roster();
 for(const id of ['city','defense','alliance','scope'])$(id).replaceChildren();
 const a=study.Alliance,c=study.City,g=study.Garrison;
 const team=study.Cohort;
 fieldBox('scope',team,'LeaderAffinity','都督相性',0,150);
 fieldBox('scope',team,'Player','玩家军团');
 fieldBox('scope',team,'Main','主军团');
 const ties=table(['成员','共事月数','相性','对都督的关系','厌恶都督']);
 team.Members.forEach((p,i)=>{
  const label='成员 '+(i+1)+' ';
  row(ties,[i+1,control(p,'Months',label+'共事月数',0,255),control(p,'Affinity',label+'相性',0,150),
    control(p,'Bond',label+'关系',0,0,[['none','无特殊关系'],['like','亲爱'],['parent','亲子'],['spouse','配偶'],['sworn','义亲']]),
    control(p,'Dislike',label+'厌恶都督')]);
 });
 $('ties').replaceChildren(ties);
 fieldBox('city',study,'Year','年份',0,349);
 fieldBox('city',study,'Mode','官职排序',0,4,['综合','武职','文职','统率与功绩','政治与功绩'].map((t,i)=>[i,t]));
 fieldBox('city',c,'Capacity','城市容量',0,2147483647);
 fieldBox('city',c,'Troops','现有兵力',0,2147483647);
 fieldBox('city',c,'RecruitID','现任募兵官编号',0,6000);
 fieldBox('city',c,'TrainingID','现任训练官编号',0,6000);
 fieldBox('defense',g,'Stock','本城可计兵力',0,2147483647);
 fieldBox('defense',g,'Native','基础留守需求',0,10000000);
 fieldBox('defense',g,'Radius','警戒半径（格）',0,48400);
 fieldBox('defense',g,'LocalKnown','本地情报完整');
 fieldBox('defense',g,'LocalInterception','本地拦截');
 fieldBox('defense',g,'TreatyFloor','符合盟友留守条件');
 g.Attackers.forEach((army,i)=>{
  fieldBox('defense',army,'Distance','敌军 '+(i+1)+' 距离（格）',0,48400);
  fieldBox('defense',army,'Troops','敌军 '+(i+1)+' 兵力',0,65535);
 });
 const forces=a.Forces.map(f=>[f.ID,'势力 '+f.ID]);
 a.Forces.forEach(f=>fieldBox('alliance',f,'Cities','势力 '+f.ID+' 城数',1,51));
 fieldBox('alliance',a,'From','提议方',1,3,forces);
 fieldBox('alliance',a,'To','接收方',1,3,forces);
 fieldBox('alliance',a,'Day','当前游戏日',0,4294967295);
 fieldBox('alliance',a,'BaseChance','基础接受率（%）',0,100);
 fieldBox('alliance',a,'CommonEnemy','存在共同敌人');
 fieldBox('alliance',a,'FromPlayer','提议方为玩家');
 fieldBox('alliance',a,'ToPlayer','接收方为玩家');
 const flag=checked(!!a.LastRefusal,'玩家曾拒绝本方'),last=number(a.LastRefusal?.Day??100,'拒绝发生日',0,4294967295);
 last.disabled=!flag.checked;
 function refusal(){
  last.disabled=!flag.checked;
  if(flag.checked)a.LastRefusal={Target:a.To,Day:Number(last.value)};
  else delete a.LastRefusal;
  clearResults();
 }
 flag.oninput=last.oninput=refusal;
 $('alliance').querySelectorAll('select')[1].addEventListener('input',refusal);
 for(const [s,x] of [['玩家曾拒绝本方',flag],['拒绝发生日',last]]){
  const label=el('label',s);label.append(x);$('alliance').append(label);
 }
}
function checkStudy(){
 for(const input of $('decisions').querySelectorAll('input')){
  if(!input.reportValidity())return false;
 }
 if(study.Alliance.LastRefusal&&(!study.Alliance.ToPlayer||study.Alliance.LastRefusal.Day>study.Alliance.Day)){
  throw Error('拒绝冷却只适用于电脑向玩家提议，拒绝发生日不能晚于当前游戏日');
 }
 return true;
}
const printID=id=>id?'#'+id:'空缺';
$('compute').onclick=guarded(async()=>{
 clearResults();
 if(!checkStudy())return;
 const seq=studyRevision;
 const r=await api('study',{...planDoc,Changes:planDelta,Study:study});
 if(seq!==studyRevision)return;
 const p=r.Posts;
 const bp=v=>(v/100).toFixed(2)+'%';
 const co=r.Cohort;
 $('support').textContent='成员支持分　'+co.Support.join('、')+'　·　合计 '+co.Total+'　·　稳定度 '+bp(co.StabilityBP)+'\n'+
 (co.Applies?'适用当前配置':'超出启用范围')+'　·　军事加成 '+bp(co.MilitaryBP)+'　·　治理加成 '+bp(co.GovernanceBP);
 let lines=['募兵官 '+printID(p.Recruit)+'　训练官 '+printID(p.Training)+'　内政官 '+printID(p.Domestic),
  (p.Demand?'尚有超过一万的缺口':'兵力缺口不超过一万')+'　·　募兵参考'+['统率','武力','智力','政治','魅力'][r.RecruitAbility]+'　·　'+(r.UseAge?'已启用年龄曲线':'按输入能力计算'),
  '官职顺序　'+r.Ranks.map(q=>'#'+q.ID+'（'+q.Score+'）').join('　›　')];
 if(r.UseAge)lines.push('有效能力（统 / 武 / 智 / 政）　'+r.Officers.map(v=>'#'+v.ID+'　'+[v.Leadership,v.Strength,v.Intelligence,v.Politics].join('/')).join('　·　'));
 $('posts').textContent=lines.join('\n');
 const b=r.Mobilize,t=r.Treaty;
 $('budget').textContent=(study.Garrison.LocalKnown?'半径内敌军 '+b.Threat:'情报不足，保留全城兵力')+'\n留守需求 '+b.Reserve+'　·　可调出 '+b.Available;
 const leader='前两强　势力 '+t.First+'、势力 '+t.Second;
 const reason=t.Block?t.Block+(t.Days?'，剩余 '+t.Days+' 天':''):'威胁扣减 '+t.Penalty+' 个百分点\n'+(study.Alliance.FromPlayer?'玩家自行决定提议':'电脑提议概率 '+t.ProposeChance+'%'+(t.Roll>=0?'，当日抽值 '+t.Roll:'')+'，'+(t.Propose?'通过':'暂缓'))+'\n'+(study.Alliance.ToPlayer?'玩家自行决定是否接受':'电脑接受率 '+t.AcceptChance+'%');
 $('deal').textContent=leader+'\n'+reason;
});
$('computeAgain').onclick=$('compute').onclick;
$('downloadStudy').onclick=guarded(()=>{
 if(checkStudy())download(new Blob([JSON.stringify(study,null,2)],{type:'application/json'}),'QXC-study.json');
});
function resetStudy(){
 study=structuredClone(sample);
 makeStudy('示例使用虚拟能力值，可直接调整。也可以从正式剧本的武将基本表选入最多 12 人。');
}
$('restoreStudy').onclick=()=>{if(confirm('恢复随包试算示例？'))resetStudy()};
window.addEventListener('beforeunload',e=>{if(size(delta)||size(edits)){e.preventDefault();e.returnValue=''}});
show('settings');
guarded(async()=>{
 const r=await fetch('/study.json');sample=await r.json();resetStudy();
 await load({},'随包核心方案');
})();

