import {memo, useEffect, useRef} from 'react'

// Decorative projected ribbon. No telemetry or location is inferred by this artwork.
export default memo(function Orbit(){
 const surface=useRef<HTMLCanvasElement>(null)
 useEffect(()=>{
   const el=surface.current!, ctx=el.getContext('2d')!
   const reduce=matchMedia('(prefers-reduced-motion: reduce)')
   let raf=0, last=-100, shown=false
   const draw=(time:number)=>{
     const w=el.width,h=el.height
     ctx.clearRect(0,0,w,h)
     ctx.globalCompositeOperation='lighter'
     for(let i=0;i<84;i++){
       const z=i/83, phase=z*5+time*.00024
       const r=80+210*z
       ctx.beginPath()
       for(let j=0;j<=180;j++){
         const a=j*Math.PI/90
         const wave=r*(1+.1*Math.cos(3*a+phase))
         const x=wave*Math.cos(a),y=wave*Math.sin(a)*.64
         const x2=.84*x+.54*y,y2=-.54*x+.84*y
         const px=w*.5+x2+(z-.5)*95
         const py=h*.5+y2+28*Math.sin(2*a+phase)
         if(j===0)ctx.moveTo(px,py)
         else ctx.lineTo(px,py)
       }
       ctx.lineWidth=i%17===0?2:1
       ctx.strokeStyle='hsla('+(180+z*85)+',96%,65%,'+(i%17===0?.85:.22)+')'
       ctx.stroke()
     }
   }
   function tick(t:number){
     if(t-last>65){draw(t);last=t}
     raf=requestAnimationFrame(tick)
   }
   const update=()=>{
     cancelAnimationFrame(raf)
     if(!shown||document.hidden)return
     if(reduce.matches||matchMedia('(max-width:760px)').matches)draw(0)
     else raf=requestAnimationFrame(tick)
   }
   const observer=new IntersectionObserver(([entry])=>{shown=entry.isIntersecting;update()})
   observer.observe(el)
   document.addEventListener('visibilitychange',update)
   reduce.addEventListener('change',update)
   return ()=>{observer.disconnect();cancelAnimationFrame(raf);document.removeEventListener('visibilitychange',update);reduce.removeEventListener('change',update)}
 },[])
 return <canvas aria-hidden="true" ref={surface} width={760} height={590}/>
})
