let thinkOn=false,searchBase='',cap4={},busy4=false
const api4=async(path,data={},signal)=>(await call('tools/'+path,data,signal)).json()
const log4=text=>$('log4').textContent=text
$('thinkBtn').onclick=()=>{thinkOn=!thinkOn;$('thinkBtn').classList.toggle('active',thinkOn);$('thinkBtn').setAttribute('aria-pressed',String(thinkOn))}
async function refresh4(){
 cap4=await api4('status')
 show('repairTools',!cap4.bundled)
 $('bridgeInfo').textContent=['Codex '+(cap4.codex?'detected':'not detected'),cap4.configured?'Entry installed':'No matching entry',cap4.verified?'Bridge contacted this session':'Awaiting ruang_status'].join(' · ')
 $('reg4').textContent=cap4.configured?'Disconnect Codex':'Connect Codex'
 $('available4').textContent=['uv','node','helpers','hermes'].map(k=>k+' · '+(cap4[k]?'Installed':'Missing')).join('   /   ')
}
function work4(btn,fn){
 btn.onclick=async()=>{btn.disabled=true;try{log4('');await fn()}catch(e){log4(e.message)}finally{btn.disabled=false}}
}
work4($('refresh4'),refresh4)
work4($('reg4'),async()=>{
 await refresh4()
 if(!await ask((cap4.configured?'Remove':'Back up and add')+' this entry in '+cap4.config+'?\n'+cap4.block))return
 await api4('codex',{Name:cap4.configured?'remove':'add',Confirm:true});await refresh4();log4('Restart Codex to reload the configuration.')
})
work4($('copy4'),async()=>{
 await refresh4()
 await navigator.clipboard.writeText(JSON.stringify({mcpServers:{ruang_ai:{command:cap4.exe,args:['--mcp']}}},null,2));log4('Copied. Merge this entry into your MCP client settings.')
})
for(let button of document.querySelectorAll('[data-install4]'))work4(button,async()=>{
 const Name=button.dataset.install4
 const detail={uv:'WinGet will install uv and accept package and source agreements.',node:'WinGet will install Node.js LTS and accept package and source agreements.',helpers:'npm will download Playwright MCP and mcp-remote.',hermes:'uv will install Python 3.14, Hermes Agent 1.0.8 and its dependencies.'}
 if(!await ask(detail[Name]+' These packages run with your user permissions. Continue?'))return
 log4('Installing '+Name+'… This can take several minutes.')
 await api4('install',{Name,Confirm:true});await refresh4();log4('Setup complete. If a tool is missing, restart Ruang AI.')
})
function localTool(Name,Query,signal){return api4('local',{Name,Query,Token:Name==='figma_get_design'?$('figToken').value.trim():'',URL:searchBase,Confirm:true},signal)}
work4($('figRun'),async()=>{log4(JSON.stringify(await localTool('figma_get_design',$('figLink').value.trim()),null,2))})
work4($('searxRun'),async()=>{
 let URL=$('searxUrl').value.trim();if(!URL)throw Error('Enter a base URL.')
 let rows=await api4('local',{Name:'ruang_search',Query:'Ruang AI',URL,Confirm:true})
 if(!rows?.length)throw Error('No results. Check the JSON endpoint.')
 searchBase=URL;log4('Using '+URL+' for web queries this session.')
})
$('resetSearch').onclick=()=>{searchBase='';$('searxUrl').value='';log4('Default search restored.')}
function removeManaged(){
 for(let i=connections.length-1;i>=0;i--)if(connections[i].Service){connections.splice(i,1);let option=[...$('saved').options].find(o=>o.value===String(i));option?.remove();for(let o of $('saved').options)if(Number(o.value)>i)o.value=Number(o.value)-1}
 $('saved').value='';selectServer('')
}
work4($('stop4'),async()=>{await api4('disconnect');removeManaged();log4('Helper stopped.')})
work4($('connect4'),async()=>{
 let Service=$('helper4').value,Dir=Service==='Serena'?$('dir4').value.trim():''
 if(!await ask('Start '+Service+' '+Dir+' with your Windows account permissions? This can access files or open an OAuth login. Another active helper will stop.'))return
 log4('Starting '+Service+'…');removeManaged()
 let {tools}=await api4('managed',{Service,Dir,Confirm:true})
 if(!tools?.length)throw Error('No tools found.')
 let i=connections.push({URL:Service,Token:'',tools,Service,Dir})-1
 $('saved').add(new Option(Service+' · '+tools.length+' tools',i));$('saved').value=i;selectServer(i)
 log4('Connected. Select a tool below or use Plugins in chat.')
})
function invokeConnected(server,Name,Args,signal){
 if(!server?.tools.some(t=>t.name===Name))throw Error('Select an available tool first.')
 let {Service,Dir,URL,Token}=server
 return Service?api4('managed',{Service,Dir,Name,Args,Confirm:true},signal):plugin('mcp',{URL,Token,Name,Args})
}
async function poll4(){
 if(busy4||document.hidden||controller||$('question').open)return
 busy4=true
 try{
 let {ID,Name,Args}=await api4('pending');if(!ID)return
 let selected=connections[$('saved').value]
 let dest=Name==='ruang_call'||Name==='ruang_tools'?selected?.URL||'no plugin':Name==='figma_get_design'?'Figma':searchBase||'public search'
 let accepted=await ask('External MCP request · '+Name+' · '+dest+'\nAllow this action and return its result to the client?\n'+JSON.stringify(Args,null,2))
 if(!(await api4('claim',{ID})).ok)return
 let Result
 try{
 if(!accepted)throw Error('Declined')
 if(Name==='ruang_call')Result=await invokeConnected(selected,Args.name,Args.arguments||{})
 else{
 let data=Name==='ruang_tools'?selected?.tools:await localTool(Name,Args?.url||Args?.query)
 Result={content:[{type:'text',text:JSON.stringify(data??[])}]}
 }
 }catch(e){Result={isError:true,content:[{type:'text',text:e.message}]}}
 await api4('reply',{ID,Result})
 }catch{}finally{busy4=false}
}
if(!demo){refresh4().catch(e=>log4(e.message));setInterval(poll4,1800)}
