import {plan,removal} from './policy.mjs'
const $=q=>document.querySelector(q)
const actions={
 install:[['نصب','راه‌اندازی RouterX','برنامه و سرویس ویندوز برای همهٔ کاربران این رایانه نصب می‌شوند.','بررسی نصب'],['Install','Set up RouterX','Install the app and Windows service for everyone on this PC.','Review installation']],
 update:[['به‌روزرسانی','به‌روزرسانی بدون وقفه','تا پایان بازی صبر می‌کنیم. پیش از نصب، نسخه و امضای بسته بررسی می‌شوند.','بررسی نسخه'],['Update','Update between games','Wait for the game to finish. Check the version and signature before installation.','Review update']],
 repair:[['تعمیر','تعمیر فایل‌های برنامه','فایل‌های آسیب‌دیده بررسی می‌شوند. تنظیمات شخصی شما حفظ می‌شوند.','بررسی تعمیر'],['Repair','Repair program files','Check damaged files and keep your personal settings.','Review repair']],
 reset:[['بازنشانی','بازگشت به تنظیمات اولیه','فقط تنظیمات محلی این کاربر بازنشانی می‌شوند. حساب شما باقی می‌ماند.','بررسی بازنشانی'],['Reset','Restore defaults','Reset local preferences for this user only. Your account stays intact.','Review reset']],
 remove:[['حذف','حذف RouterX','نشست‌های فعال باید پایان یابند. فقط سرویس و قواعد شبکهٔ متعلق به RouterX حذف می‌شوند.','بررسی حذف'],['Uninstall','Remove RouterX','End active sessions first. Only RouterX services and network rules will be removed.','Review removal']]
}
let lang=0,mode='install'
const t=(fa,en)=>lang?en:fa
for(const key of Object.keys(actions)){
 const b=document.createElement('button')
 b.id=key
 b.onclick=()=>{mode=key;render()}
 $('nav').append(b)
}
function render(){
 document.documentElement.lang=t('fa','en')
 document.documentElement.dir=t('rtl','ltr')
 $('#language').textContent=t('English','فارسی')
 $('#theme').textContent=document.documentElement.classList.contains('light')?t('تیره','Dark'):t('روشن','Light')
 for(const [key,pair] of Object.entries(actions)){
   $('#'+key).textContent=pair[lang][0]
   $('#'+key).setAttribute('aria-pressed',String(mode===key))
 }
 const [,title,desc,action]=actions[mode][lang]
 $('h1').textContent=title
 $('#desc').textContent=desc
 $('#action').textContent=action
 $('details').open=false
 $('summary').textContent=t('مسیر و دسترسی‌ها','Location and permissions')
 $('#info').textContent=t('برای تغییر فایل‌های محافظت‌شده، تأیید مدیر ویندوز لازم است.','Windows administrator approval is required to change protected files.')
 $('label').hidden=!['reset','remove'].includes(mode)
 $('#erase').checked=false
 $('label span').textContent=t('تنظیمات محلی این کاربر پاک شود','Clear my local preferences')
 $('#status').textContent=''
 $('#action').disabled=mode==='reset'
 $('footer').textContent=t('پیش‌نمایش تعاملی • تغییری در رایانه ایجاد نمی‌شود.','Interactive preview • No changes will be made to this PC.')
}
$('#erase').onchange=()=>{$('#action').disabled=mode==='reset'&&!$('#erase').checked;$('#status').textContent=''}
$('#theme').onclick=()=>{document.documentElement.classList.toggle('light');render()}
$('#language').onclick=()=>{lang=1-lang;render()}
$('#action').onclick=()=>{
 const state={profile:'standard',installed:mode!=='install',playing:mode==='update',trusted:true,spaceOK:true,consent:true,eraseConsent:$('#erase').checked}
 const result=plan(mode,state)
 if(mode==='remove'||mode==='reset'){
   const request=removal(mode,state,state.eraseConsent)
   $('#status').textContent=request.resetPreferences?t('حذف تنظیمات انتخاب شد.','Preferences marked for removal.'):t('تنظیمات حفظ می‌شوند.','Preferences will be kept.')
 }else $('#status').textContent=result==='defer'?t('نمونهٔ بازی فعال • به‌روزرسانی به تعویق افتاد.','Example game active • Update deferred.'):t('مرحلهٔ بعدی تأیید مدیر ویندوز است.','Windows administrator approval would follow.')
}
render()
