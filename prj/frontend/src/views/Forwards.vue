<script setup>
import {computed,ref,onMounted} from 'vue'
import ForwardEntryLink from '@/components/ForwardEntryLink.vue'
import TunnelProxyControl from '@/components/TunnelProxyControl.vue'
import GroupedServerSelect from '@/components/GroupedServerSelect.vue'
import {api} from '@/api'
import {modal} from '@/utils/modal'
import {configs,active,busy,check,toggle,persist,proxyAddress} from '@/utils/forwards'
import {ElMessage} from 'element-plus'
const tab=ref('local'),servers=ref([]),form=ref(null)
const tabs = [{name:'local', label:'端口转发'}, {name:'dynamic', label:'动态转发'}]
const rows = computed(() => Object.fromEntries(tabs.map(t => [t.name, configs.value.filter(c => c.Kind === t.name)])))
const canSave = computed(() => !busy.value && form.value?.Name.trim() && form.value.Server && form.value.Port && (form.value.Kind === 'dynamic' || form.value.Target))
const serverName=id=>servers.value.find(s=>s.id===id)?.name||'服务器已移除'
onMounted(async()=>{servers.value=await api.listServers()})
function edit(row){form.value=row?{...row}:{ID:crypto.randomUUID(),Kind:tab.value,Name:'',Server:servers.value[0]?.id||'',Target:'',Port:tab.value==='dynamic'?1080:8080,Note:''}}
async function save(start) {
  if (canSave.value && await check(form.value, {save:true, start})) form.value=null
}
async function remove(f){try{await modal.confirm('删除「'+f.Name+'」的转发配置？','删除配置')}catch{return}persist(configs.value.filter(c=>c.ID!==f.ID))}
async function copy(f){try{await navigator.clipboard.writeText(proxyAddress(f));ElMessage.success('代理地址已复制')}catch{ElMessage.info(proxyAddress(f))}}
</script>
<template>
<section class="page-container forwards">
  <el-tabs v-model="tab">
    <el-tab-pane v-for="pane in tabs" :key="pane.name" :label="pane.label" :name="pane.name" lazy>
      <header>
        <strong>{{pane.label}} <small>{{rows[pane.name].length}}</small></strong>
        <div class="header-actions">
          <TunnelProxyControl v-if="pane.name==='dynamic'"/>
          <el-button type="primary" @click="edit()">新增配置</el-button>
        </div>
      </header>
      <el-table :data="rows[pane.name]" row-key="ID" stripe :empty-text="'暂无'+pane.label+'配置'">
    <el-table-column prop="Name" label="名称" min-width="120" show-overflow-tooltip/>
    <el-table-column label="服务器" min-width="110" show-overflow-tooltip><template #default="{row}">{{serverName(row.Server)}}</template></el-table-column>
    <el-table-column label="本机入口" min-width="190" show-overflow-tooltip><template #default="{row}"><ForwardEntryLink v-if="row.Kind==='local'" :config="row"/><span v-else>{{proxyAddress(row)}}</span> <el-button v-if="row.Kind==='dynamic'" size="small" text type="primary" @click="copy(row)">复制</el-button></template></el-table-column>
    <el-table-column v-if="pane.name==='local'" prop="Target" label="目标地址" min-width="150" show-overflow-tooltip/>
    <el-table-column prop="Note" label="备注" show-overflow-tooltip/>
    <el-table-column label="状态" width="86"><template #default="{row}"><el-tag :type="active.includes(row.ID)?'success':'info'">{{active.includes(row.ID)?'运行中':'已停用'}}</el-tag></template></el-table-column>
    <el-table-column label="操作" width="166" fixed="right"><template #default="{row}">
      <div class="list-row-actions">
        <el-button size="small" text type="primary" :disabled="busy" @click="toggle(row)">{{active.includes(row.ID)?'停用':'启用'}}</el-button>
        <el-button size="small" text type="primary" :disabled="busy || active.includes(row.ID)" @click="edit(row)">编辑</el-button>
        <el-dropdown trigger="click">
          <el-button size="small" text class="more-btn">更多<el-icon class="el-icon--right"><ArrowDown/></el-icon></el-button>
          <template #dropdown><el-dropdown-menu><el-dropdown-item :disabled="busy || active.includes(row.ID)" @click="remove(row)">删除</el-dropdown-item></el-dropdown-menu></template>
        </el-dropdown>
      </div>
    </template></el-table-column>
      </el-table>
      <p v-if="pane.name==='dynamic'" class="proxy-help">启用节点后开启系统代理，或者使用浏览器或其他代理工具选择SOCKS5，填写本机入口。</p>
    </el-tab-pane>
  </el-tabs>
  <el-dialog :model-value="!!form" :title="tab==='local'?'端口转发配置':'动态转发配置'" width="min(520px,92vw)" :close-on-click-modal="false" @close="form=null">
    <el-form v-if="form" label-position="top">
      <el-form-item label="名称"><el-input v-model="form.Name" maxlength="80"/></el-form-item>
      <el-form-item label="SSH 服务器"><GroupedServerSelect v-model="form.Server" :servers="servers"/></el-form-item>
      <el-form-item v-if="tab==='local'" label="目标地址"><el-input v-model.trim="form.Target" placeholder="10.0.0.5:5432 或 https://intranet.example"/></el-form-item>
      <el-form-item label="本机监听端口"><el-input-number v-model="form.Port" :min="1" :max="65535" :precision="0"/></el-form-item>
      <el-form-item label="备注"><el-input v-model="form.Note" maxlength="300"/></el-form-item>
    </el-form>
    <template #footer>
      <el-button :disabled="busy" @click="form=null">取消</el-button>
      <el-button :disabled="!canSave" @click="save(false)">完成</el-button>
      <el-button type="primary" :disabled="!canSave" @click="save(true)">完成并启用</el-button>
    </template>
  </el-dialog>
</section>
</template>
<style scoped>
.forwards header {display:flex; align-items:center; justify-content:space-between; margin:4px 0 16px}
.forwards small, .proxy-help {color:var(--el-text-color-secondary); font-size:12px}
.header-actions {display:flex;align-items:center;flex-wrap:wrap;justify-content:flex-end;gap:8px}
.proxy-help {margin:12px 0; line-height:1.6}
</style>
