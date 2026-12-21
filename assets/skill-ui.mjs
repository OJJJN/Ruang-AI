// Classic script loaded before the main view. Only the compiled adapter map can request a package.
let packInventory={},packFilter='All'
const formats4={txt:'TXT',grid:'PNG',png:'PNG',ipynb:'IPYNB',xlsx:'XLSX',pptx:'PPTX',docx:'DOCX',pdf:'PDF'}
const prompt4={
 xlsx:'Return a Markdown table of the requested data with a header. Use literal values. Label assumptions and do not claim calculations were verified.',
 pptx:'Write a concise outline. Start each slide with a Markdown heading followed by up to five short bullets.',
 docx:'Write the finished document with Markdown headings and short paragraphs.',
 pdf:'Write the finished document with headings and paragraphs.',
 txt:'Return only one short line of plain ASCII for a banner.',
 png:'Return just a short caption under 160 characters for a local text card.',
 grid:'Return only 16 lines of 16 digits each for a pixel art grid. Palette 0 cream, 1 dark, 2 green, 3 mint, 4 yellow, 5 red, 6 purple, 7 navy.',
 ipynb:'Write notebook notes and fenced Python code blocks. The user must review them before executing. Nothing will be run automatically.'
}
function skillBadge(n){
 const [kind,f]=SkillAudit[n]
 if(kind!=='Export')return kind
 const s=packInventory[n]
 return s?(s.ready?'Ready':'Setup on use'):'Checking'
}
async function loadInventory(){
 packInventory=await api4('skills')
 if(packTab==='hermes')drawPack()
}
function skillRow(n,label){
 const [kind,f,requirements]=SkillAudit[n],state=packInventory[n]
 add(label,skillBadge(n)+(f?' · '+formats4[f]:'')+(state?.package?' · '+state.package:''),'skillBadge','small')
 add(label,requirements,'skillReq','small')
 if(state?.package){
 let button=add(label,state.ready?'Remove package':'Set up now','','button')
 button.onclick=async()=>{
 if(locked())return
 let remove=state.ready
 if(remove&&!await ask('Remove '+state.package+'? This keeps your documents and skill guide.'))return
 button.disabled=true
 try{
 button.textContent=remove?'Removing…':'Checking resources and verifying package…'
 await api4(remove?'remove':'prepare',{Name:n,Confirm:true})
 await loadInventory()
 }catch(e){button.textContent='Retry';button.disabled=false;note(e.message)}
 }
 }
}
async function prepareFile(n,info,signal){
 const state=(await api4('skills',{},signal))[n]
 if(!state)throw Error('Adapter unavailable. Update Ruang AI.')
 if(!state.ready){
 info.textContent='Checking disk, CPU and memory · Installing and testing '+state.package+'…'
 await api4('prepare',{Name:n,Confirm:true},signal)
 packInventory[n]={...state,ready:true}
 }
 info.textContent='Preparing '+formats4[SkillAudit[n][1]]+' draft…'
}
function fileButton(log,n,answer){
 const ext=formats4[SkillAudit[n][1]],label='Download '+ext
 const btn=add(log,label,'skillDownload','button')
 btn.onclick=async()=>{
 btn.disabled=true;btn.textContent='Creating '+ext+'…'
 try{
 const file=await (await call('tools/export',{Name:n,Query:answer,Confirm:true})).blob()
 const link=document.createElement('a');link.href=URL.createObjectURL(file);link.download=n+'.'+ext.toLowerCase();link.click()
 setTimeout(()=>URL.revokeObjectURL(link.href),30000)
 }catch(e){note(e.message)}finally{btn.disabled=false;btn.textContent=label}
 }
}
