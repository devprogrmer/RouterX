// Preserve the precision of the service display in both languages.
export function numberLabel(fa:boolean,value:number,places=0){
 const digits=value.toFixed(places)
 return fa?digits.replace(/[0-9]/g,d=>'۰۱۲۳۴۵۶۷۸۹'[Number(d)]).replace('.','٫'):digits
}
export const latency=(fa:boolean,micros:number)=>numberLabel(fa,micros/1000,1)+' ms'
export const packetLoss=(fa:boolean,basisPoints:number)=>numberLabel(fa,basisPoints/100,2)+(fa?'٪':'%')
