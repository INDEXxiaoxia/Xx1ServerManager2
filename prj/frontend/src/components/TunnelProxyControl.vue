<script setup>
import {computed,ref,watch,onMounted,onBeforeUnmount} from 'vue'
import {active,busy} from '@/utils/forwards'
import {ElMessage} from 'element-plus'
defineProps({inline:Boolean})
const state=ref(null), error=ref(''), saving=ref(false)
let revision=0, timer
async function load(){
  const seq=++revision
  try {
    const value=await window.go.main.App.TunnelProxyState()
    if(seq===revision){state.value=value;error.value=''}
  } catch(e){if(seq===revision)error.value=String(e)}
}
async function toggle(enabled){
  saving.value=true
  try {await window.go.main.App.SetTunnelProxyFollow(enabled)}
  catch(e){ElMessage.error(String(e))}
  finally{await load();saving.value=false}
}
watch(()=>active.value.join(','),load)
onMounted(()=>{load();timer=setInterval(load,5000)})
onBeforeUnmount(()=>{clearInterval(timer);revision++})
const label=computed(()=>error.value || state.value?.Warning?'需检查':state.value?.Active?'已启用':state.value?.Follow?'等待隧道':'已关闭')
</script>
<template>
  <div v-if="inline && (state?.Supported || error)" class="inline-proxy">
    <div class="proxy-setting">
      <span>系统代理 · {{label}}</span>
      <el-switch aria-label="系统代理跟随动态转发" :model-value="state?.Follow" :disabled="busy || saving || !state" @change="toggle"/>
    </div>
    <el-alert v-if="error || state?.Warning" type="warning" :closable="false" :title="error || state.Warning"/>
  </div>
  <el-popover v-else-if="!inline && (state?.Supported || error)" trigger="click" placement="bottom-end" :width="300" @show="load">
    <template #reference><el-button :type="state?.Active?'success':undefined" plain>系统代理 · {{label}}</el-button></template>
    <div class="proxy-setting"><strong>跟随动态转发</strong><el-switch :model-value="state?.Follow" :disabled="busy || saving || !state" @change="toggle"/></div>
    <p>隧道启用后，使用 Windows 系统代理的应用将通过该服务器访问网络。隧道停止后恢复原代理设置。</p>
    <el-alert v-if="error || state?.Warning" type="warning" :closable="false" :title="error || state.Warning"/>
  </el-popover>
</template>
<style scoped>
.inline-proxy{padding:4px 12px;background:var(--el-fill-color-light);border-radius:var(--el-border-radius-base)}
.proxy-setting{display:flex;justify-content:space-between;align-items:center;gap:12px}
p{font-size:13px;line-height:1.6;margin:8px 0;color:var(--el-text-color-secondary)}
</style>
