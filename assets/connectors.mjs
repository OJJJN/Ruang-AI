// Keep credentials in this page's memory and send them only to the fixed service handler.
const serviceKeys=new Map()
const providers={
 github:['GitHub','Personal access token (optional)'], 'fitness-nutrition':['USDA','API key (optional)'],
 box:['Box','Access token'],agentmail:['AgentMail','API key'],canvas:['Canvas','Access token','school.instructure.com'],
 'youtube-content':['YouTube Data API','API key'],stocks:['Alpha Vantage','API key'],'parallel-cli':['Parallel','API key'],
 codex:['OpenAI Responses','API key','Model ID'],'claude-code':['Anthropic Messages','API key','Model ID'],
 grok:['xAI','API key','Model ID'],opencode:['OpenRouter','API key','Model ID'],
 image:['OpenAI Images','API key','Image model ID'],gmail:['Gmail','Read-only OAuth access token'],
 'gif-search':['GIPHY','API key'],siyuan:['Local SiYuan','API token'],telephony:['Twilio','Auth token','Account SID'],
 shop:['Shopify','Admin access token','store.myshopify.com'],'teams-meeting-pipeline':['Microsoft Graph','Calendar read access token']
}
function connectService(id){
 const [name,key,field]=providers[id],dlg=$('serviceDialog')
 if(dlg.open)return Promise.resolve(false)
 $('serviceName').textContent=name
 $('serviceKey').placeholder=key;$('serviceKey').value=''
 $('serviceExtra').placeholder=field||'';$('serviceExtra').value=serviceKeys.get(id)?.Service||''
 show('serviceExtra',!!field);show('serviceForget',serviceKeys.has(id))
 show('serviceGoogle',id==='gmail')
 return new Promise(resolve=>{
 dlg.returnValue=''
 dlg.onclose=()=>{$('serviceKey').value='';$('serviceExtra').value='';resolve(dlg.returnValue==='ok')}
 $('serviceSave').onclick=()=>{
 let Token=$('serviceKey').value.trim(),Service=$('serviceExtra').value.trim()
 if(!Token)return $('serviceKey').focus()
 if(field&&!Service)return $('serviceExtra').focus()
 serviceKeys.set(id,{Token,Service})
 dlg.close('ok');serviceButtons()
 }
 $('serviceForget').onclick=()=>{serviceKeys.delete(id);dlg.close();serviceButtons()}
 $('serviceGoogle').onclick=()=>{dlg.close();$('plug').click();let d=$('client').closest('details');if(d){d.open=true;d.scrollIntoView()}}
 dlg.showModal();$('serviceKey').focus()
 })
}
function serviceButtons(){
 let root=$('serviceButtons');root.replaceChildren()
 for(let [k,[title]] of Object.entries(providers)){
 let b=add(root,title+(serviceKeys.has(k)?' · Saved for session':''),'','button')
 b.onclick=()=>connectService(k)
 }
}
function routeRow(n,label){
 const [category,action,hint,id]=SkillRoutes[n]
 if(providers[id]){
 let b=add(label,'Set up '+providers[id][0],'','button');b.onclick=()=>connectService(id)
 }
 if(category==='Needs host'){
 let b=add(label,'Use a connected MCP tool','','button')
 b.onclick=()=>{if(!connections[$('saved').value]){$('plug').click();note('Connect a compatible MCP server and select a tool first.');return}
 tab(false);$('q').value='/'+n+' ';resizeQ();$('q').focus()}
 }
}
function chooseSources(accept,multiple){
 return new Promise((resolve,reject)=>{
 let i=document.createElement('input');i.type='file';i.accept=accept;i.multiple=multiple
 i.onchange=()=>resolve([...i.files]);i.oncancel=()=>reject(Error('File selection canceled.'))
 i.click()
 })
}
function parseFeed(s){
 if(s.trim().startsWith('{')){
 let items=JSON.parse(s).items
 if(!Array.isArray(items))throw Error('Expected JSON Feed items.')
 return items.slice(0,15).map(x=>[x.title,x.url,String(x.content_text||x.summary||'').slice(0,300)].join(' ')).join('\n')
 }
 if(/<!DOCTYPE/i.test(s))throw Error('Unsupported feed declaration.')
 const doc=new DOMParser().parseFromString(s,'application/xml')
 return [...doc.querySelectorAll('item,entry')].slice(0,15).map(x=>[x.querySelector('title')?.textContent,x.querySelector('link')?.getAttribute('href')||x.querySelector('link')?.textContent,(x.querySelector('summary,description')?.textContent||'').slice(0,300)].join(' ')).join('\n')
}
function sourceText(action,s){
 if(action==='feed')return parseFeed(s)
 if(action==='har'){
 const counts=new Map()
 for(let e of JSON.parse(s).log.entries.slice(0,5000)){
 let host=new URL(e.request.url).hostname
 let key=[host,String(e.request.method).slice(0,10),Number(e.response.status)].join(' ')
 counts.set(key,1+(counts.get(key)||0))
 }
 return [...counts].map(([k,c])=>k+' × '+c).join('\n')
 }
 if(action==='extract'||action==='markup'){
 const t=document.createElement('template');t.innerHTML=s;let d=t.content
 d.querySelectorAll('script,style,noscript,iframe,object').forEach(x=>x.remove())
 if(action==='extract')return d.textContent.replace(/\s+/g,' ').trim()
 let ids=[...d.querySelectorAll('[id]')].map(x=>x.id)
 const labels=new Set([...d.querySelectorAll('label[for]')].map(l=>l.htmlFor))
 return JSON.stringify({imagesWithoutAlt:d.querySelectorAll('img:not([alt])').length,duplicateIDs:ids.length-new Set(ids).size,possiblyUnlabelled:[...d.querySelectorAll('input:not([type=hidden]),textarea,select')].filter(x=>!x.closest('label')&&!x.hasAttribute('aria-label')&&!x.hasAttribute('aria-labelledby')&&!labels.has(x.id)).length})
 }
 if(action==='eml')return s.split(/\r?\n\r?\n/).slice(1).join('\n').slice(0,6000)
 if(action==='imports')return s.split('\n').filter(l=>/^\s*(?:from |import |.*?require\(|use )/.test(l)).slice(0,60).join('\n')||'No matching imports'
 return s.split('\n').length+' lines\n'+s.slice(0,3500)
}
async function frames(file,output,signal){
 const v=document.createElement('video'),url=URL.createObjectURL(file),canvas=document.createElement('canvas')
 canvas.width=72;canvas.height=27
 let ctx=canvas.getContext('2d',{willReadFrequently:true}),samples=[]
 function once(event){return new Promise((ok,bad)=>{
 let timer=setTimeout(()=>bad(Error('Video decoding timed out.')),5000)
 v['on'+event]=()=>{clearTimeout(timer);ok()};v.onerror=()=>{clearTimeout(timer);bad(Error('Unsupported video format.'))}
 })}
 try{
 let loaded=once('loadeddata');v.src=url;v.muted=true;await loaded
 if(!Number.isFinite(v.duration)||v.duration<=0)throw Error('Invalid video duration.')
 for(let i=0;i<24;i++){
 signal.throwIfAborted();let ready=once('seeked');v.currentTime=(i+0.5)*Math.min(v.duration,4)/24;await ready
 ctx.drawImage(v,0,0,72,27);let data=ctx.getImageData(0,0,72,27).data,t=''
 for(let k=0;k<data.length;k+=4)t+='@%#*+=-:. '[Math.floor((data[k]+data[k+1]+data[k+2])/77)]+(k%288===284?'\n':'')
 samples.push(t)
 }
 const pre=add(output,samples[0],'asciiPreview','pre'),b=add(output,'Play preview','','button')
 b.onclick=()=>{b.disabled=true;let i=0;const timer=setInterval(()=>{pre.textContent=samples[i++];if(i===samples.length||!pre.isConnected){clearInterval(timer);b.disabled=false}},160)}
 return 'Converted the first '+Math.min(4,v.duration).toFixed(1)+' seconds to 24 local ASCII frames. Do not infer video content.'
 }finally{v.removeAttribute('src');v.load();URL.revokeObjectURL(url)}
}
async function localSource(action,output,signal){
 const accept={frames:'video/*',eml:'.eml',har:'.har,.json',feed:'.xml,.rss,.atom,.json',extract:'.html,.htm',markup:'.html,.htm'}[action]||'.py,.go,.ts,.tsx,.js,.jsx,.md,.txt,.rs,.java,.cs,.diff,.patch,.css,.html,.sql'
 const files=await chooseSources(accept,['code','imports'].includes(action))
 if(!files.length||files.length>12||files.reduce((v,f)=>v+f.size,0)>(action==='frames'?32:2)*1048576)throw Error('Use up to 12 files totaling 2 MiB or one video under 32 MiB.')
 if(action==='frames')return frames(files[0],output,signal)
 let rows=[]
 for(let f of files){
 if(/(^\.env|\.pem$|\.key$|credentials|id_rsa)/i.test(f.name))throw Error('Do not select credentials.')
 let s=await f.text();signal.throwIfAborted()
 rows.push(f.name+' · '+sourceText(action,s).slice(0,Math.floor(6500/files.length)))
 }
 return rows.join('\n\n')
}
function downloadDraft(root,name,data,type){
 let btn=add(root,'Download '+name,'skillDownload','button')
 btn.onclick=()=>{let a=document.createElement('a');a.download=name;a.href=URL.createObjectURL(new Blob([data],{type}));a.click();setTimeout(()=>URL.revokeObjectURL(a.href),30000)}
}
function safeHTML(text){
 let t=document.createElement('template');t.innerHTML=text.replace(/^```html\s*|\s*```$/gi,'')
 let allowed=new Set('section header main nav article aside footer div span p h1 h2 h3 h4 h5 h6 br hr table thead tbody th tr td ul li ol pre code strong small em b i style button figure figcaption svg rect circle path line text g polygon polyline ellipse'.split(' '))
 for(let el of [...t.content.querySelectorAll('*')]){
 if(!allowed.has(el.localName)){el.remove();continue}
 for(let a of [...el.attributes])if(!/^(class|id|style|viewBox|width|height|fill|stroke|stroke-width|d|x|y|cx|cy|rx|ry|r|points|x1|x2|y1|y2|transform)$/.test(a.name))el.removeAttribute(a.name)
 }
 return '<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src \'none\'; style-src \'unsafe-inline\'; base-uri \'none\'; form-action \'none\'"><style>body{font:16px system-ui;background:white;color:#252525;padding:20px}</style>'+t.innerHTML
}
function routeOutput(action,raw,log,q){
 if(action==='html'){
 let body=safeHTML(raw),d=add(log,'','','details');add(d,'Preview static page','','summary')
 let frame=add(d,'','draftFrame','iframe');frame.setAttribute('sandbox','');frame.title='Static preview';frame.srcdoc=body
 downloadDraft(log,'design.html',body,'text/html')
 }
 if(action==='markdown')downloadDraft(log,'DESIGN.md',raw,'text/markdown')
 if(action==='javascript')downloadDraft(log,'sketch.js',raw.replace(/^```\w*\s*|\s*```$/g,''),'text/plain')
 if(action==='drawing'){
 const labels=q.split(/\n|->|→/).map(l=>l.trim()).filter(Boolean).slice(0,32)
 const elements=labels.flatMap((text,i)=>{
 let base={id:'label'+i,x:60,y:30+i*100,width:440,height:60,angle:0,strokeColor:'#215841',backgroundColor:'transparent',fillStyle:'solid',strokeWidth:2,strokeStyle:'solid',roughness:1,opacity:100,groupIds:[],seed:i+1,version:1,versionNonce:i+1,isDeleted:false,boundElements:[],updated:1,link:null,locked:false}
 return [{...base,id:'box'+i,type:'rectangle'},{...base,type:'text',x:76,y:46,width:410,height:26,fontSize:20,fontFamily:2,text:text.slice(0,40),originalText:text.slice(0,40),textAlign:'left',verticalAlign:'top',lineHeight:1.25,containerId:null},...(i?[{...base,type:'arrow',id:'arrow'+i,x:280,y:base.y-40,width:0,height:38,points:[[0,0],[0,38]],endArrowhead:'arrow',startArrowhead:null}]:[])]
 })
 downloadDraft(log,'flow.excalidraw',JSON.stringify({type:'excalidraw',version:2,source:'Ruang AI',elements,appState:{},files:{}}),'application/json')
 }
}
async function runConnection(n,q,output,signal){
 const [kind,action,usage,id]=SkillRoutes[n]
 let label=n,text=''
 if(kind==='Local file'){
 text=await localSource(action,output,signal)
 }else if(action==='mcp'){
 const conn=connections[$('saved').value]
 if(!conn)throw Error('Select a connected MCP server in Plugins.')
 const x=await invokeList(conn,signal)
 text=JSON.stringify(x.tools?.map(t=>[t.name,t.description,t.inputSchema])||[])
 }else if(action==='manual'){
 const conn=connections[$('saved').value],tool=conn?.tools[$('tool').value]
 if(!tool)throw Error('Select a compatible tool under Plugins.')
 let args=JSON.parse($('args').value||'{}')
 if(!await ask('Use '+tool.name+' on '+conn.URL+' for /'+n+'? This runs the selected tool exactly once. Check the server and arguments. It may change data or incur charges.\n'+JSON.stringify(args,null,2)))throw Error('Canceled.')
 const result=await invokeConnected(conn,tool.name,args,signal)
 if(result.isError)throw Error('The selected MCP tool failed.')
 text=JSON.stringify(result.content);label=tool.name
 }else if(['mail','lookup','image','consult','comfy','docker','modal'].includes(action)){
 let query=q.split(' | ')[0].trim()
 if(action==='consult'||action==='image')query=q
 if(id&&providers[id]&&kind!=='Public API'&&!serviceKeys.has(id)&&!(action==='mail'&&access)){
 if(!await connectService(id))throw Error('Connection canceled. Add credentials in Plugins.')
 }
 const conf=serviceKeys.get(id)||{}
 label=providers[id]?.[0]||id||n
 const message=usage+'\n\n'+(action==='image'||action==='consult'?'This may use paid API credits. ':'')+'Run '+label+(conf.Service?' · '+conf.Service:'')+'? Results may be stored in this local conversation.\n\n'+query
 if(!await ask(message))throw Error('Canceled.')
 signal.throwIfAborted()
 if(action==='mail'){
 const mail=await (await call('plugin/mail',{Token:conf.Token||access,Text:query==='inbox'?'':query},signal)).json()
 text=mail.text||'No matching inbox messages.'
 }else{
 const result=await api4('provider',{Name:id||(action==="docker"?"docker":n),Query:query,Confirm:true,...conf},signal)
 if(result.png){
 const bytes=Uint8Array.from(atob(result.png),c=>c.charCodeAt(0)),img=add(output,'','serviceImage','img')
 img.alt='Generated image';let uri=URL.createObjectURL(new Blob([bytes],{type:'image/png'}));img.onload=()=>URL.revokeObjectURL(uri);img.src=uri
 downloadDraft(output,n+'.png',bytes,'image/png')
 text='One PNG was generated and attached. Do not describe unseen image content.'
 }else text=result.text
 }
 }
 if(!text)return []
 return [{label:'[P1] '+label,text:text.slice(0,7200)}]
}
async function invokeList(conn,signal){
 const {URL,Token,Service,Dir}=conn
 return Service?api4('managed',{Service,Dir,Confirm:true},signal):(await call('plugin/mcp',{URL,Token},signal)).json()
}
