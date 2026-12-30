import {useEffect,useState} from 'react'
import {getCurrentWindow} from '@tauri-apps/api/window'
import {Minus,Square,Copy,X} from 'lucide-react'

export const nativeFrame=location.hostname==='tauri.localhost'

// Pass dragging to Windows so edge docking and moving between monitors use
// the system move loop. Never start a drag from an interactive descendant.
export function moveFrame(event:React.MouseEvent<HTMLElement>){
  if(!nativeFrame||event.target!==event.currentTarget||event.button!==0)return
  const win=getCurrentWindow()
  if(event.detail===2)void win.toggleMaximize()
  else void win.startDragging()
}

export default function Caption({fa}:{fa:boolean}){
  const [max,setMax]=useState(false)
  const [failed,setFailed]=useState(false)
  const win=getCurrentWindow()
  useEffect(()=>{
    let generation=0
    const sync=()=>{
      const current=++generation
      getCurrentWindow().isMaximized().then(value=>{
        if(current===generation)setMax(value)
      }).catch(()=>setFailed(true))
    }
    sync()
    window.addEventListener('resize',sync)
    return ()=>{generation++;window.removeEventListener('resize',sync)}
  },[])
  const label=max?(fa?'بازگرداندن اندازه':'Restore window'):(fa?'بیشینه کردن':'Maximize window')
  const min=fa?'کمینه کردن':'Minimize window'
  const close=fa?'بستن پنجره':'Close window'
  function run(action:Promise<void>){
    setFailed(false)
    action.catch(()=>setFailed(true))
  }
  return <div dir="ltr" className="caption" role="group" aria-label={fa?'پنجره':'Window'}>
    <button aria-label={min} title={min} onClick={()=>run(win.minimize())}><Minus/></button>
    <button aria-label={label} title={label} onClick={()=>run(win.toggleMaximize())}>{max?<Copy/>:<Square/>}</button>
    <button aria-label={close} title={close} onClick={()=>run(win.close())}><X/></button>
    {failed&&<span role="alert" dir="auto">{fa?'فرمان پنجره اجرا نشد':'Window command failed'}</span>}
  </div>
}
