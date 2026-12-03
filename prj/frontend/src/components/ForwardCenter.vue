<script setup>
import {computed,ref,onMounted,onBeforeUnmount} from 'vue'
import {EventsOn} from '../../wailsjs/runtime/runtime'
import {configs,active,progress,busy,toggle,refresh,proxyAddress} from '@/utils/forwards'
import ForwardEntryLink from './ForwardEntryLink.vue'
import TunnelProxyControl from './TunnelProxyControl.vue'
const open=ref(false)
const groups=computed(()=>[
  {kind:'local',title:'端口转发',rows:configs.value.filter(f=>f.Kind==='local')},
  {kind:'dynamic',title:'动态转发',rows:configs.value.filter(f=>f.Kind==='dynamic')}
])
const steps=computed(()=>progress.value?.dynamic?['检查本机端口','连接 SSH 服务器']:['检查本机端口','连接 SSH 服务器','从服务器连接目标'])
let timer,off,disposed=false
onMounted(()=>{
  off=EventsOn('forward:step',(id,n)=>{if(progress.value?.id===id && busy.value)progress.value.step=n})
  async function poll(){try{await refresh()}finally{if(!disposed)timer=setTimeout(poll,2500)}}
  poll()
})
onBeforeUnmount(()=>{disposed=true;clearTimeout(timer);off?.()})
</script>
<template>
  <button v-if="active.length" class="task-float forward-float" @click="open=true">SSH 隧道 · {{active.length}}</button>
  <el-drawer v-model="open" title="转发管理" size="min(420px, 100vw)" direction="rtl" append-to-body destroy-on-close :close-on-click-modal="false" :close-on-press-escape="false">
    <section v-for="group in groups" :key="group.kind" class="forward-group">
      <h3>{{group.title}} <small>{{group.rows.length}}</small></h3>
      <TunnelProxyControl v-if="group.kind==='dynamic'" inline/>
      <p v-if="!group.rows.length" class="empty">暂无{{group.title}}配置</p>
      <div v-for="f in group.rows" :key="f.ID" class="session">
        <div class="details"><strong>{{f.Name}}</strong>
          <el-tag size="small" :type="active.includes(f.ID)?'success':'info'">{{active.includes(f.ID)?'运行中':'已停用'}}</el-tag>
          <p v-if="group.kind==='local'"><ForwardEntryLink :config="f"/> → {{f.Target}}</p>
          <p v-else>{{proxyAddress(f)}}</p>
        </div>
        <el-button size="small" :disabled="busy" @click="toggle(f)">{{active.includes(f.ID)?'停用':'启用'}}</el-button>
      </div>
    </section>
  </el-drawer>
  <el-dialog :model-value="!!progress" :title="progress?.name" width="min(510px,92vw)" append-to-body :show-close="!busy" :close-on-click-modal="false" :close-on-press-escape="!busy" @close="progress=null">
    <template v-if="progress">
      <el-steps direction="vertical" :space="56" :active="progress.done?steps.length:progress.step" finish-status="success" :process-status="progress.error?'error':'process'">
        <el-step v-for="s in steps" :key="s" :title="s"/>
      </el-steps>
      <el-alert v-if="progress.error || progress.done" :closable="false" :type="progress.error?'error':'success'" :title="progress.error || (progress.save ? (progress.start ? '配置已保存，隧道已启用' : '校验通过，配置已保存') : '隧道已启用')"/>
    </template>
  </el-dialog>
</template>
<style scoped>
.forward-group + .forward-group{margin-top:24px}
.forward-group h3{margin:0 0 10px;font-size:15px}
.forward-group small,.empty{color:var(--el-text-color-secondary)}
.details{min-width:0;overflow-wrap:anywhere}.details strong{margin-right:8px}
.session{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 0;border-bottom:1px solid var(--line)}
.session p{overflow-wrap:anywhere;color:var(--ink-2);margin:4px 0}
</style>
