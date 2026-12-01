<script setup>
import ProcessMemory from '../ops/ProcessMemory.vue'
import {themeState} from '@/theme'
import {ordered, dragRow} from '@/utils/list-order'

import GroupedServerSelect from "@/components/GroupedServerSelect.vue"
import {ref, watch, onMounted} from 'vue'
import {useRoute} from 'vue-router'
import {ElMessage} from 'element-plus'
import {modal} from '@/utils/modal'
import {api} from '@/api'

const tab = ref('processes')
const route = useRoute()
const servers = ref([])
const selectedId = ref(route.query.serverId || localStorage.getItem('xx1.server.services/Index.vue') || '')
watch(selectedId, id => localStorage.setItem('xx1.server.services/Index.vue', id || ''))
const services = ref([])
const loading = ref(false)
const keyword = ref('')
const statusDialog = ref(false)
const statusText = ref('')
const statusTitle = ref('')

const filtered = () => {
  const rows = services.value || []
  if (!keyword.value) return rows
  const k = keyword.value.toLowerCase()
  return rows.filter(r => (r.name || '').toLowerCase().includes(k) || (r.description || '').toLowerCase().includes(k))
}

async function loadServers() {
  servers.value = await api.listServers()
  if (!servers.value.some(s => s.id === selectedId.value) && servers.value.length) selectedId.value = servers.value[0].id
}

async function loadServices() {
  if (!selectedId.value) return
  const id = selectedId.value
  services.value = []
  loading.value = true
  try {
    const rows = await api.getServicesWithEnabled(id)
    if (id === selectedId.value) services.value = rows
  } catch (e) {
    ElMessage.error('加载服务失败：' + e)
  } finally {
    if (id === selectedId.value) loading.value = false
  }
}

async function onChange() {
  if (tab.value === 'services') await loadServices()
}

function stateType(srv) {
  if (srv.activeState === 'active') return 'success'
  if (srv.activeState === 'failed') return 'danger'
  return 'info'
}

async function action(row, act) {
  const label = {start: '启动', stop: '停止', restart: '重启', enable: '设置自启', disable: '取消自启'}[act]
  if (['stop'].includes(act)) {
    await modal.confirm(`确定${label}服务「${row.name}」吗？`, '提示', {type: 'warning'})
  }
  try {
    const r = await api.serviceAction(selectedId.value, row.name, act)
    if (r.status === 'success') ElMessage.success(`${row.name} ${label}成功`)
    else ElMessage.error(`${row.name} ${label}失败：` + (r.stderr || r.stdout))
    loadServices()
  } catch (e) {
    ElMessage.error(`${label}失败：` + e)
  }
}

async function showStatus(row) {
  statusTitle.value = row.name
  statusText.value = await api.getServiceStatus(selectedId.value, row.name)
  statusDialog.value = true
}

onMounted(async () => {
  await loadServers()
  if (tab.value === 'services') await loadServices()
})
</script>

<template>
  <div class="page-container">
    <div class="card mb-12">
      <div class="flex-between service-controls">
        <div class="flex-between service-controls" style="gap: 12px">
          <GroupedServerSelect v-model="selectedId" placeholder="选择服务器" @change="onChange" :servers="servers" />
          <el-input v-if="tab === 'services'" v-model="keyword" placeholder="搜索服务" clearable style="width: 220px" />
        </div>
        <el-button v-if="tab === 'services'" :loading="loading" @click="loadServices">刷新</el-button>
      </div>
    </div>

    <el-tabs v-model="tab" @tab-change="name => { if (name === 'services') loadServices() }">
      <el-tab-pane label="内存与进程" name="processes" />
      <el-tab-pane label="服务管理" name="services" />
    </el-tabs>
    <ProcessMemory v-if="tab === 'processes' && selectedId" :key="selectedId" :server-id="selectedId" />
    <div v-if="tab === 'services'" class="card">
      <el-table row-key="name" :data="ordered(filtered(), 'services:'+selectedId, 'name')" v-loading="loading" :element-loading-text="themeState.name === 'sakura' ? '正在读取服务列表…' : undefined" stripe>
        <el-table-column width="36" label=""><template #default="{row}"><span class="drag-grip" v-bind="dragRow(filtered(), 'services:'+selectedId, row, 'name')">⠿</span></template></el-table-column>
        <el-table-column prop="name" label="服务名" min-width="200" class-name="mono" />
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column label="状态" width="110">
          <template #default="{row}">
            <el-tag :type="stateType(row)" size="small">{{ row.activeState }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="自启" width="80">
          <template #default="{row}">
            <el-tag :type="row.enabled === 'enabled' ? 'success' : 'info'" size="small">
              {{ row.enabled === 'enabled' ? '是' : '否' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="210" fixed="right">
          <template #default="{row}">
            <div class="op-bar">
              <el-button size="small" text type="primary" @click="showStatus(row)">状态</el-button>
              <el-button size="small" text type="success" @click="action(row, 'start')">启动</el-button>
              <el-button size="small" text type="warning" @click="action(row, 'restart')">重启</el-button>
              <el-dropdown trigger="click" @command="cmd => action(row, cmd)">
                <el-button size="small" text class="more-btn">
                  更多<el-icon class="el-icon--right"><ArrowDown /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="stop" :disabled="row.activeState !== 'active'">停止</el-dropdown-item>
                    <el-dropdown-item command="enable" v-if="row.enabled !== 'enabled'">设置自启</el-dropdown-item>
                    <el-dropdown-item command="disable" v-else>取消自启</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog :close-on-click-modal="false" :close-on-press-escape="false" v-model="statusDialog" :title="`服务状态 - ${statusTitle}`" width="600px">
      <pre class="mono status-text">{{ statusText || '（无输出）' }}</pre>
    </el-dialog>
  </div>
</template>

<style scoped>
.service-controls{flex-wrap:wrap;max-width:100%;gap:10px}
.op-bar {
  display: flex;
  align-items: center;
  white-space: nowrap;
}
.op-bar .el-button {
  padding-left: 6px;
  padding-right: 6px;
  margin-left: 0;
}
.more-btn { color: var(--ink-3); }
.status-text {
  background: var(--terminal-bg);
  color: var(--terminal-fg);
  padding: 12px 14px;
  border-radius: 10px;
  max-height: 400px;
  overflow-y: auto;
}
</style>