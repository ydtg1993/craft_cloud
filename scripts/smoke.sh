#!/usr/bin/env bash
# Builds a throwaway copy with an isolated profile and a unique Wails instance ID.
set -euo pipefail
cd "$(dirname "$0")/.."
if ! go version >/dev/null 2>&1 && [[ -x /snap/go/current/bin/go ]]; then
  export GOROOT=/snap/go/current
  export PATH="$GOROOT/bin:$PATH"
fi
test -f frontend/dist/index.html || { echo "Run bash scripts/build.sh first"; exit 1; }
work="$(mktemp -d)"
trap 'rm -r -- "$work"' EXIT
mkdir -p "$work/frontend/public"
cp frontend/public/cc.png "$work/frontend/public/"
cp go.mod go.sum main.go bridge.go "$work/"
cp -R internal "$work/"
cp -R frontend/dist "$work/frontend/"
cd "$work"
sed -i 's/cc\.craftcloud\.desktop\.v[23]/cc.craftcloud.smoke.v3/g' main.go
if [[ "${CRAFTCLOUD_TEST_COMPACT:-0}" = 1 ]]; then
  sed -i 's/Width: 1200, Height: 800/Width: 860, Height: 620/' main.go
fi
# Supply only the native folder picker result in this disposable build.
mkdir -p sync-test/child
printf 'sync data' > sync-test/child/check.txt
sed -i '/case "pick":/a\        if q.Mode == "folder" { return filepath.Abs("sync-test") }' bridge.go
cat > smoke.go <<'GO'
package main
import (
  "fmt"
  "os"
  "path/filepath"
)
func(b *Bridge) SmokeDrop() error {
  dir, err := filepath.Abs("sample")
  if err != nil { return err }
  b.app.Event.Emit("files-dropped", []string{dir})
  return nil
}
func(b *Bridge) SmokeRemoveFixture() error {return os.Remove("sync-test/child/check.txt")}
func(b *Bridge) SmokeFile() (string,error) {return filepath.Abs("sample/nested/nested.txt")}
func(b *Bridge) SmokeMedia() ([]string,error) {
  dir,err:=filepath.Abs("media")
  if err!=nil {return nil,err}
  return filepath.Glob(filepath.Join(dir,"*"))
}
func(b *Bridge) Report(msg string) { fmt.Println(msg);go b.app.Quit() }
GO
cat >> frontend/dist/index.html <<'HTML'
<script type="module">
import {Call} from '/wails/runtime.js'
const sleep = ms => new Promise(r => setTimeout(r,ms))
const invoke=(op,q={})=>Call.ByName('main.Bridge.Invoke',op,JSON.stringify({Token:'local',...q}))
async function waitFor(selector) {
 for(let i=0;i<80;i++){
   const el=document.querySelector(selector)
   if(el)return el
   await sleep(60)
 }
 throw new Error('missing '+selector)
}
async function checkLogo(selector) {
 const logo = await waitFor(selector)
 await logo.decode()
 if (!logo.src.endsWith('/cc.png') || logo.naturalWidth !== 256 || logo.naturalHeight !== 256 || !logo.getClientRects().length)
   throw new Error('wrong logo on '+selector)
}
async function checkLanguage(root) {
 const toggle=await waitFor(root+' .language-trigger')
 toggle.click()
 const list=await waitFor(root+' [role=listbox]')
 const options=list.querySelectorAll('[role=option]')
 if(options.length!==6||!list.getClientRects().length)throw new Error('language menu missing in '+root)
 options[1].click()
 await sleep(30)
 if(toggle.textContent.trim()!=='English'||list.getClientRects().length)throw new Error('language not selected')
 toggle.click()
 await sleep(30)
 options[0].click()
 await sleep(30)
 if(toggle.textContent.trim()!=='简体中文')throw new Error('language not restored')
}
async function checkRange(sec) {
 const filter=await waitFor('button[aria-label="日期筛选"]')
 const stamp=s=>new Date((s+8*3600)*1000).toISOString().slice(0,19).replace('T',' ')
 const fill=(input,s)=>{
   input.focus()
   input.value=stamp(s)
   input.dispatchEvent(new Event('input',{bubbles:true}))
 }
 filter.click()
 const range=await waitFor('dialog .time-range')
 const [start,end]=range.querySelectorAll('input')
 const panel=range.closest('.body')
 if(panel.scrollWidth>panel.clientWidth+1 || panel.scrollHeight>panel.clientHeight+1)throw new Error('time picker overflow')
 if(getComputedStyle(start).color!==getComputedStyle(range).color)throw new Error('unreadable time input')
 fill(start,sec+1)
 fill(end,sec)
 range.querySelector('button.primary').click()
 await waitFor('dialog .time-range .error')
 fill(start,sec)
 range.querySelector('button.primary').click()
 await waitFor('.toolbar button.primary[aria-label="日期筛选"]')
 await waitFor('.filename[title="Smoke"]')
 filter.click()
 const updated=await waitFor('dialog .time-range')
 if([...updated.querySelectorAll('input')].some(input=>input.value!==stamp(sec)))throw new Error('second precision lost')
 fill(updated.querySelector('input'),sec-60)
 document.querySelector('dialog header button').click()
 await sleep(50)
 filter.click()
 const reopened=await waitFor('dialog .time-range')
 if(reopened.querySelector('input').value!==stamp(sec))throw new Error('cancel applied a time filter')
 reopened.querySelector('.row button:nth-last-child(2)').click()
 await waitFor('.toolbar button:not(.primary)[aria-label="日期筛选"]')
}
let result
try{
 await checkLogo('.gate-top .brand img')
 if(!document.querySelector(".gate-foot").textContent.includes("v3.0.0"))throw new Error("wrong app version")
 await checkLanguage('.gate-top')
 const credentials=await waitFor('.credentials a')
 if(credentials.href!=='https://my.telegram.org/apps')throw new Error('wrong credentials page')
 const localMode=await waitFor('button.local')
 localMode.click()
 await waitFor('.app .entry')
 await checkLogo('aside .brand img')
 const scanner = await waitFor('.desk-top .scan-telegram')
 if (!scanner.getClientRects().length || scanner.disabled) throw new Error('missing scanner in local mode')
 scanner.click()
 await waitFor('dialog .connect-scan')
 if(document.querySelector('dialog .library'))throw new Error('scanner opened without a Telegram account')
 document.querySelector('dialog header button').click()
 await invoke('mkdir',{Parent:'me',Name:'Smoke'})
 const view=await invoke('list',{Parent:'me'})
 if(view.Items.length!==1||view.Items[0].Name!=='Smoke')throw new Error('wrong directory')
 const before=(await invoke('summary')).Settings.Theme
 if (document.querySelectorAll('aside nav button').length!==4) throw new Error('unexpected navigation entries')
 const aboutButton=await waitFor('aside nav button:last-child')
 aboutButton.click()
 await checkLogo('dialog .brand img')
 document.querySelector('dialog header button').click()
 const settingsButton=await waitFor('aside nav button:nth-child(3)')
 settingsButton.click()
 const form=await waitFor('.settings')
 if(form.querySelectorAll('[role=combobox]').length!==1||!form.querySelector('.policy .badge')) throw new Error('unexpected settings controls')
 const rateCopy = form.querySelector('.policy .rate-copy').textContent
 if(!rateCopy.includes('上传至少间隔 10 秒') || !rateCopy.includes('删除至少间隔 3 秒')) throw new Error('wrong pacing intervals in settings')
 const flat=await waitFor('.policy input[aria-describedby="flat-hint"]')
 if(flat.checked)throw new Error('flat upload must be opt-in')
 flat.click()
 const toggle=await waitFor('.desk-top button.square')
 if(document.querySelectorAll('.desk-top button').length!==1)throw new Error('unexpected extra header button in local mode')
 toggle.click()
 await waitFor(before==='light'?'html.dark':'html:not(.dark)')
 await checkLanguage('.settings')
 if (await invoke("ffmpeg")) { await waitFor(".media-tool .mint") } else { await waitFor(".install-media:not(:disabled)") }
 const picker=form.querySelector('.language-trigger'), path=form.querySelector('.download-options input')
 if(getComputedStyle(picker).backgroundColor!==getComputedStyle(path).backgroundColor || picker.offsetHeight!==path.offsetHeight)throw new Error('language and download fields do not match')
 const panelStyle=getComputedStyle(form.querySelector('.policy'))
 if(document.documentElement.classList.contains('dark') && panelStyle.borderTopColor===panelStyle.color)throw new Error('dark panel uses text color as its outline')
 form.querySelector('.title button').click()
 await waitFor('.toast')
 const after=(await invoke('summary')).Settings
 if(after.Theme===before||'Delay' in after||'Jitter' in after)throw new Error('settings overwrite theme or expose fixed delays')
 if(!after.Flat)throw new Error('flat upload setting was lost')
 const filesButton=await waitFor('aside nav button:first-child')
 filesButton.click()
 await checkRange(view.Items[0].Time)
 const addSync = await waitFor('.toolbar .add-sync')
 if(addSync.closest('.toolbar').scrollWidth>addSync.closest('.toolbar').clientWidth+1)throw new Error('sync toolbar overflow')
 addSync.click()
 const editor=await waitFor('dialog .sync-editor')
 if(editor.scrollWidth>editor.clientWidth+1)throw new Error('sync editor overflow')
 const template=editor.querySelector('textarea')
 template.value='Backup · {name}'
 template.dispatchEvent(new Event('input',{bubbles:true}))
 editor.querySelector('.primary').click()
 const props=await waitFor('.sync-properties')
 await waitFor('.sync-now:not(:disabled)')
 if(!props.textContent.includes('Backup · {name}') || !props.textContent.includes('sync-test'))throw new Error('sync properties did not open')
 const auto=await waitFor('.sync-policy input')
 if(auto.checked) throw new Error('unexpected automatic opt-in')
 auto.click()
 await waitFor('.sync-policy input:checked')
 await waitFor('.sync-values span:last-child')
 const inspect=async predicate=>{
   for(let i=0;i<60;i++){
     const s=await invoke('summary')
     if(predicate(s))return s
     await sleep(90)
   }
   throw new Error('sync state timeout '+predicate.toString())
 }
 const added=(await inspect(s=>s.Settings.Auto && s.Watches.length===1)).Watches[0]
 props.querySelector('.sync-now').click()
 await inspect(s=>s.Watches[0].State==='done' && s.Watches[0].Count===1)
 await waitFor('.sync-properties .badge.done')
 if (!props.querySelector('.sync-performance')?.textContent.includes('1 / 1'))throw new Error('missing sync counters')
 props.querySelector('.sync-edit').click()
 const interval=await waitFor('.sync-editor input[type=number]')
 interval.value='2'
 interval.dispatchEvent(new Event('input',{bubbles:true}))
 document.querySelector('.sync-editor .primary').click()
 await inspect(s=>s.Watches[0].Every===2 && s.Watches[0].Last>0)
 props.querySelector('.sync-stop').click()
 ;(await waitFor('dialog dialog button.danger')).click()
 await inspect(s=>!s.Watches.length && s.Stopped[added.ID]?.Every===2)
 const resume=await waitFor('.sync-resume')
 if (!props.textContent.includes('Backup · {name}'))throw new Error('lost stopped folder metadata')
 resume.click()
 const restoring=await waitFor('.sync-editor')
 if(restoring.querySelector('input[type=number]').value!=='2')throw new Error('lost scan interval')
 restoring.querySelector('.primary').click()
 await inspect(s=>s.Watches[0]?.ID===added.ID && !s.Stopped[added.ID])
 await waitFor('.sync-now')
 document.querySelector('dialog header button').click()
 const syncName=await waitFor('.filename[title="sync-test"]')
 syncName.parentElement.querySelector('.more').click()
 ;(await waitFor('.menu.fixed button:last-child')).click()
 await waitFor('.sync-properties')
 if(document.querySelector('dialog .body').scrollWidth>document.querySelector('dialog .body').clientWidth+1)throw new Error('sync properties overflow')
 // The only source removed here belongs to the throwaway smoke profile.
 const restoredWatch=(await invoke('summary')).Watches[0]
 await invoke('watch',{Watch:{...restoredWatch,Mirror:true},Confirm:true})
 await Call.ByName('main.Bridge.SmokeRemoveFixture')
 await invoke('scan',{ID:added.ID})
 await inspect(s=>s.Watches[0].NeedsConfirmation && s.Watches[0].Count===1)
 await waitFor('.sync-properties .error')
 document.querySelector('.sync-now').click()
 const mirrorConfirm=await waitFor('dialog dialog button.danger')
 if(!mirrorConfirm.closest('dialog').textContent.includes('确认删除 1'))throw new Error('missing mirror preview')
 mirrorConfirm.click()
 await inspect(s=>s.Watches[0].State==='done'&&s.Watches[0].Count===0)
 document.querySelector('dialog header button').click()
 syncName.parentElement.querySelector('.file-art').click()
 ;(await waitFor('.toolbar .open-sync')).click()
 await waitFor('.sync-properties')
 document.querySelector('dialog header button').click()
 const sub=await waitFor('.filename[title="child"]')
 sub.parentElement.querySelector('.more').click()
 ;(await waitFor('.menu.fixed button:last-child')).click()
 ;(await waitFor('dialog .open-sync')).click()
 await waitFor('.sync-properties')
 document.querySelector('dialog header button').click()
 document.querySelector('.crumbs button').click()
 const saved=await waitFor('.starter button')
 saved.click()
 const child=await waitFor('.entry .filename[title="Smoke"]')
 child.parentElement.querySelector('.file-art').click()
 await waitFor('.split button[title$="Smoke"]')
 if(!(await waitFor('.desk-top .scan-telegram')).getClientRects().length)throw new Error('missing scanner inside folder')
 await Call.ByName('main.Bridge.SmokeDrop')
 const uploadedName=await waitFor('.entry .filename[title="nested.txt"]')
 if(uploadedName.parentElement.querySelector('.file-art text')?.textContent.trim()!=='TXT')throw new Error('missing file type label')
 const uploaded=await invoke('list',{Parent:view.Items[0].ID})
 if(uploaded.Items?.length!==1||uploaded.Items[0].Chat!=='me'||uploaded.Items[0].Name!=='nested.txt')throw new Error('wrong folder or chat after drop')
 const media=await Call.ByName('main.Bridge.SmokeMedia')
 if(media?.length) {
   await invoke('upload',{Parent:view.Items[0].ID, Paths:media})
   for(const [filename,type] of [['sample.mp4','video'],['sample.mp3','audio'],['sample.png','img']]){
     const name=await waitFor('.entry .filename[title="'+filename+'"]')
     name.parentElement.querySelector('.file-art').click()
     const player=await waitFor('dialog '+type)
     if(type==='img'){
       await player.decode()
       if(!player.naturalWidth)throw new Error('image decode failed')
     }else{
       player.muted=true
       await Promise.race([player.play(),sleep(4000)])
       await sleep(600)
       if(!player.duration || player.currentTime<=0 || player.error || (type==='video'&&!player.videoWidth))
         throw new Error(type+' did not play inside WebKit')
       player.pause()
     }
     document.querySelector('dialog header button').click()
     await sleep(80)
   }
   console.info('Verified media playback')
 }
 await inspect(s=>s.Active===0)
 const dest=view.Items[0].ID
 async function newDir(parent,name){
   await invoke('mkdir',{Parent:parent,Name:name})
   return (await invoke('list',{Parent:parent})).Items.find(n=>n.Name===name).ID
 }
 const batchFolder=await newDir(dest,"Batch1")
 await newDir(dest,"Batch2")
 const deeper=await newDir(batchFolder,"deeper")
 const sourceFile=await Call.ByName('main.Bridge.SmokeFile')
 await invoke('upload',{Parent:deeper,Paths:[sourceFile]})
 await inspect(s=>s.Active===0)
 document.querySelector('.selection .row:last-child > button:last-child')?.click()
 await sleep(60)
 for(const name of ["Batch1","Batch2","nested.txt"]){
   const item=await waitFor('.filename[title="'+name+'"]')
   item.parentElement.querySelector('.check').click()
 }
 const del=await waitFor('.selection button[title="删除"]')
 del.click()
 const verify=await waitFor('dialog form .danger:not(:disabled)')
 if(!verify.form.querySelector('p').textContent.trim().startsWith('2 '))throw new Error("wrong recursive impact "+verify.form.textContent.trim().slice(0,200))
 // A second upload completes after the preview. The first confirm must
 // refresh the impact without sending a single removal.
 await invoke('upload',{Parent:batchFolder,Paths:[sourceFile]})
 await inspect(s=>s.Active===0)
 verify.click()
 await waitFor('dialog .error')
 const renewed=await waitFor('dialog form .danger:not(:disabled)')
 if(!renewed.form.querySelector('p').textContent.trim().startsWith('3 '))throw new Error('missing renewed deletion preview')
 if(!(await invoke('list',{Parent:batchFolder})).Items?.some(n=>!n.Dir))throw new Error('unexpected deletion')
 renewed.click()
 for(let i=0;document.querySelector('dialog') && i<40;i++)await sleep(60)
 if(document.querySelector('dialog'))throw new Error('deletion not submitted '+document.querySelector('dialog').textContent.slice(-120))
 await inspect(s=>s.Active===0)
 const leftovers=(await invoke('list',{Parent:dest})).Items||[]
 if(leftovers.some(n=>['Batch1','Batch2','nested.txt'].includes(n.Name))||leftovers.length!==(media||[]).length)throw new Error('wrong recursive deletion result '+JSON.stringify(leftovers.map(f=>f.Name))+' '+JSON.stringify((await invoke('summary',{Mode:'jobs'})).Jobs.filter(j=>j.Kind==='delete'||j.Kind==='rmdir').map(j=>[j.Status,j.Error])))
 document.querySelector('aside nav button:nth-child(2)').click()
 await waitFor('.job.box')
 const initialJobs=document.querySelectorAll('.job.box').length
 await sleep(1500)
 if(!initialJobs || document.querySelectorAll('.job.box').length!==initialJobs)throw new Error('task page lost its rows on refresh')
 document.querySelector('button.profile').click()
 await waitFor('dialog button.primary')
 const logout=[...document.querySelectorAll('dialog button')].find(el=>el.textContent.trim()==='退出登录')
 if(!logout)throw new Error('missing sign-out option')
 logout.click()
 ;(await waitFor('dialog button.danger')).click()
 await waitFor('button.local')
 result='PASS desktop'
}catch(e){result=String(e)}
await Call.ByName('main.Bridge.Report',result)
</script>
HTML
mkdir -p sample/nested
printf 'sample' > sample/nested/nested.txt
if [[ "${CRAFTCLOUD_TEST_MEDIA:-0}" = 1 ]]; then
  mkdir media
  ffmpeg -loglevel error -f lavfi -i color=c=blue:s=320x180:r=12 -t 3 -c:v libx264 -pix_fmt yuv420p media/sample.mp4
  ffmpeg -loglevel error -f lavfi -i anullsrc=r=44100:cl=mono -t 3 -c:a libmp3lame media/sample.mp3
  cp frontend/public/cc.png media/sample.png
fi
CGO_ENABLED=0 go build -tags purego -o "$work/check" .
CRAFTCLOUD_HOME="$work/data" timeout 45s "$work/check" | tee "$work/result"
grep -qx 'PASS desktop' "$work/result"
