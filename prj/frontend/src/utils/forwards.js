import {ref} from 'vue'
import {ElMessage} from 'element-plus'

const key='xx1.ssh.forward.configs'
export const configs=ref(JSON.parse(localStorage.getItem(key)||'[]'))
export const active=ref([])
export const progress=ref(null)
export const busy=ref(false)
export const proxyAddress=f=>'socks5://127.0.0.1:'+f.Port
export function persist(list){
  localStorage.setItem(key,JSON.stringify(list))
  configs.value=list
}
export async function refresh(){
  active.value=await window.go.main.App.ActiveForwards()
}
export async function check(f,{save=false,start=true}={}){
  if(busy.value)return false
  busy.value=true
  const p={id:f.ID,name:f.Name,step:0,dynamic:f.Kind==='dynamic',error:'',done:false,save,start}
  progress.value=p
  try {
    await window.go.main.App.CheckForward(f,start)
    if(save){
      const updated=configs.value.some(c=>c.ID===f.ID)
        ? configs.value.map(c=>c.ID===f.ID?{...f}:c)
        : [...configs.value,{...f}]
      try{persist(updated)}catch(error){
        if(start)await window.go.main.App.StopForward(f.ID)
        throw error
      }
    }
    await refresh()
    progress.value.done=true
    return true
  } catch(e){progress.value.error=String(e);return false}
  finally{busy.value=false}
}
export async function toggle(f){
  if(active.value.includes(f.ID)){
    try{await window.go.main.App.StopForward(f.ID);await refresh()}catch(e){ElMessage.error(String(e))}
  }else await check(f)
}
