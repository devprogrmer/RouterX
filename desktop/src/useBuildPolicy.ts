import {useEffect,useState} from 'react'

const store='frame.windows.repair'
const valid=(key:string)=>/^[a-f0-9]{64}$/.test(key)
type Saved={id:string;mode:number}

// An explicit preference stores the repair mode only. Neither selecting a
// build, comparing a direct path nor starting traffic survives a refresh.
function read():Saved[]{
 const value:unknown=JSON.parse(localStorage.getItem(store)??'[]')
 if(!Array.isArray(value))return []
 return value.slice(0,32).filter(row=>row&&typeof row.id==='string'&&valid(row.id)&&
   Number.isInteger(row.mode)&&row.mode>=0&&row.mode<=5).map(({id,mode})=>({id,mode}))
}
function saved(id:string){
 if(!valid(id))return
 try{return read().find(row=>row.id===id)?.mode}catch{return}
}

export default function useBuildPolicy(id:string){
 const [draft,setDraft]=useState<Saved>()
 const [stored,display]=useState<Saved>()
 const [error,warn]=useState(false)
 const [comparison,allow]=useState<string>()
 useEffect(()=>{
   setDraft(undefined)
   allow(undefined)
   warn(false)
   const mode=saved(id)
   display(mode===undefined?undefined:{id,mode})
 },[id])
 const current=stored?.id===id?stored.mode:undefined
 const profile=draft?.id===id?draft.mode:current??0
 function setProfile(mode:number){
   setDraft({id,mode})
   if(mode===1)allow(undefined)
 }
 function update(remember:boolean){
   if(!valid(id))return
   try{
     const rows=read().filter(row=>row.id!==id)
     if(remember)rows.unshift({id,mode:profile})
     if(rows.length)localStorage.setItem(store,JSON.stringify(rows.slice(0,32)))
     else localStorage.removeItem(store)
     display(remember?{id,mode:profile}:undefined)
     warn(false)
   }catch{warn(true)}
 }
 return {profile,setProfile,compare:comparison===id,setCompare:(on:boolean)=>allow(on?id:undefined),
   saved:current,update,error,canSave:valid(id)}
}
