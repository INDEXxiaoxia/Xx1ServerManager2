<script setup>
import {ordered, dragRow} from '@/utils/list-order'

import {ref, onMounted, onErrorCaptured} from 'vue'
import {ElMessage} from 'element-plus'
import {modal} from '@/utils/modal'
import {api} from '@/api'
import PresetFormDialog from '@/components/PresetFormDialog.vue'

const tab = ref('commands')
const commands = ref([])
const paths = ref([])
const pageError = ref('')

// 新增/编辑对话框改为复用 PresetFormDialog（终端快捷面板用同一个组件），避免两处各写一套表单
const dialogVisible = ref(false)
const dialogType = ref('command')
const dialogItem = ref(null)

// 组件内错误兜底：渲染错误直接显示在页面内，便于定位
onErrorCaptured((err, instance, info) => {
  pageError.value = `${err && err.message ? err.message : err}\n[${info}]`
  return false
})

async function load() {
  try {
    commands.value = (await api.listPresetCommands()) || []
    paths.value = (await api.listPresetPaths()) || []
  } catch (e) {
    pageError.value = '加载预设数据失败: ' + e
  }
}
onMounted(load)

function openAdd(type) {
  dialogType.value = type
  dialogItem.value = null
  dialogVisible.value = true
}

function openEdit(item, type) {
  dialogType.value = type
  dialogItem.value = item
  dialogVisible.value = true
}

async function remove(type, item) {
  await modal.confirm(`确定删除「${item.name}」吗？`, '提示', {type: 'warning'})
  if (type === 'command') await api.deletePresetCommand(item.id)
  else await api.deletePresetPath(item.id)
  ElMessage.success('已删除')
  load()
}
</script>

<template>
  <div class="page-container">
    <div v-if="pageError" class="page-error">{{ pageError }}</div>
    <el-tabs v-model="tab">
      <el-tab-pane label="预设命令" name="commands"><div class="card">
        <div class="new-preset"><el-button type="primary" @click="openAdd('command')">新建命令</el-button></div>
        <el-table row-key="id" :data="ordered(commands, 'commands', 'id')" stripe>
        <el-table-column width="36" label=""><template #default="{row}"><span class="drag-grip" v-bind="dragRow(commands, 'commands', row, 'id')">⠿</span></template></el-table-column>
          <el-table-column prop="name" label="名称" min-width="120" />
          <el-table-column prop="category" label="分类" width="90">
            <template #default="{row}"><el-tag size="small">{{ row.category || '其他' }}</el-tag></template>
          </el-table-column>
          <el-table-column prop="command" label="命令" min-width="260" show-overflow-tooltip class-name="mono" />
          <el-table-column prop="description" label="描述" min-width="160" show-overflow-tooltip />
          <!-- 操作列留足宽度（约可容纳 3 个按钮），保证按钮始终不换行 -->
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{row}">
              <div class="op-bar">
                <el-button size="small" text type="primary" @click="openEdit(row, 'command')">编辑</el-button>
                <el-button size="small" text type="danger" @click="remove('command', row)">删除</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        <div class="count">共 {{ commands.length }} 条</div>
      </div>

      </el-tab-pane>
      <el-tab-pane label="预设路径" name="paths"><div class="card">
        <div class="new-preset"><el-button type="primary" @click="openAdd('path')">新建路径</el-button></div>
        <el-table row-key="id" :data="ordered(paths, 'paths', 'id')" stripe>
        <el-table-column width="36" label=""><template #default="{row}"><span class="drag-grip" v-bind="dragRow(paths, 'paths', row, 'id')">⠿</span></template></el-table-column>
          <el-table-column prop="name" label="名称" min-width="120" />
          <el-table-column prop="path" label="路径" min-width="260" show-overflow-tooltip class-name="mono" />
          <el-table-column prop="description" label="描述" min-width="160" show-overflow-tooltip />
          <!-- 操作列留足宽度（约可容纳 3 个按钮），保证按钮始终不换行 -->
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{row}">
              <div class="op-bar">
                <el-button size="small" text type="primary" @click="openEdit(row, 'path')">编辑</el-button>
                <el-button size="small" text type="danger" @click="remove('path', row)">删除</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        <div class="count">共 {{ paths.length }} 条</div>
      </div>
      </el-tab-pane>
    </el-tabs>

    <PresetFormDialog
      v-model="dialogVisible"
      :type="dialogType"
      :item="dialogItem"
      @saved="load"
    />
  </div>
</template>

<style scoped>
.new-preset { display:flex; justify-content:flex-end; margin-bottom:12px; }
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
.count {
  margin-top: 10px;
  color: var(--ink-3);
  font-size: 13px;
}
.page-error {
  background: var(--red-soft);
  color: var(--red);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  padding: 10px 12px;
  margin-bottom: 12px;
  font-family: Consolas, Menlo, monospace;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>