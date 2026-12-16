<template>
  <div class="server-selector">
    <div class="selector-header">
      <span class="selector-title">选择服务器</span>
      <el-button size="small" text type="primary" :disabled="!selectedCount" @click="clearSelection">清空选择</el-button>
    </div>
    <div class="selection-info">
      <el-tag type="success" size="small">已选择 {{ selectedCount }} 台</el-tag>
    </div>
    <el-input v-model="filterText" placeholder="搜索服务器..." clearable size="small" class="search-input">
      <template #prefix><el-icon><Search /></el-icon></template>
    </el-input>
    <el-tree
      ref="treeRef"
      :data="treeData"
      :props="treeProps"
      :filter-node-method="filterNode"
      node-key="id"
      show-checkbox
      default-expand-all
      :expand-on-click-node="false"
      class="server-tree"
      @check="handleCheck"
    >
      <template #default="{data}">
        <span class="tree-node" v-bind="nodeDragAttrs(data)">
          <el-icon v-if="data.type === 'group'" class="node-icon"><Folder /></el-icon>
          <el-icon v-else class="node-icon"><Monitor /></el-icon>
          <span class="node-label">{{ data.label }}</span>
          <span v-if="data.type === 'server'" class="server-info">{{ data.host }}</span>
        </span>
      </template>
    </el-tree>
  </div>
</template>

<script setup>
import {ordered, dragRow} from "@/utils/list-order"
import {ref, computed, watch, onMounted} from 'vue'
import {api} from '@/api'
import {groupIdOf, orderedGroups} from '@/utils/groups'

const props = defineProps({
  // 已选中的服务器 id：从外部状态恢复选择（如离开页面再回来）
  selectedServerIds: {type: Array, default: () => []}
})
const emit = defineEmits(['update:selected-servers'])
const filterText = ref('')
const treeRef = ref(null)
const groups = ref([])
const servers = ref([])
const checkedNodes = ref([])

const treeProps = {children: 'children', label: 'label'}

// 分组顺序与总览一致：有服务器的分组在前，未分组最后
const treeData = computed(() => {
  const data = []
  const svs = ordered(servers.value, 'servers')
  return ordered(orderedGroups(svs, groups.value), 'groups')
    .map(g => {
      const gs = g.isUngrouped ? svs.filter(s => !groupIdOf(s)) : svs.filter(s => groupIdOf(s) === g.id)
      return {id: g.id, label: `${g.name} (${gs.length})`, type: 'group', children: gs.map(toNode)}
    })
    .filter(node => node.children.length > 0)
})

function toNode(s) {
  return {id: s.id, label: s.name, type: 'server', host: s.host, server: s}
}

function nodeTitle(data) {
  if (data.type === 'server') {
    return data.host ? `${data.label} (${data.host})` : data.label
  }
  return data.label || ''
}

function nodeDragAttrs(data) {
  const base = data.type === 'group'
    ? dragRow(treeData.value, 'groups', data)
    : dragRow(servers.value, 'servers', data)
  return {...base, title: nodeTitle(data)}
}

const selectedCount = computed(() => checkedNodes.value.filter(n => n.type === 'server').length)

watch(filterText, val => treeRef.value?.filter(val))

onMounted(load)

// 树数据就绪或被外部状态变更后，恢复勾选状态
watch(
  [treeData, () => props.selectedServerIds],
  async () => {
    await Promise.resolve()
    if (!treeRef.value) return
    const ids = props.selectedServerIds || []
    if (ids.length) treeRef.value.setCheckedKeys(ids, false)
    else treeRef.value.setCheckedKeys([], false)
    checkedNodes.value = treeRef.value.getCheckedNodes()
  },
  {immediate: true}
)

async function load() {
  try {
    servers.value = await api.listServers()
    groups.value = await api.listGroups()
  } catch (e) {
    // 忽略加载失败，页面会自行提示
  }
}

function handleCheck() {
  checkedNodes.value = treeRef.value.getCheckedNodes()
  emit('update:selected-servers', checkedNodes.value.filter(n => n.type === 'server').map(n => n.server))
}

function clearSelection() {
  treeRef.value?.setCheckedKeys([])
  checkedNodes.value = []
  emit('update:selected-servers', [])
}

function filterNode(value, data) {
  if (!value) return true
  const s = value.toLowerCase()
  if (data.type === 'server') {
    return (data.label || '').toLowerCase().includes(s) || (data.host || '').toLowerCase().includes(s)
  }
  return (data.label || '').toLowerCase().includes(s)
}
</script>

<style scoped>
.server-selector {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.selector-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.selector-title { font-weight: 600; font-size: 14px; }
.selection-info { margin-bottom: 8px; }
.search-input { margin-bottom: 8px; }
.server-tree {
  flex: 1;
  overflow-y: auto;
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 8px;
  background: var(--panel-2);
}
.tree-node {
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 0;
  padding: 2px 4px;
  border-radius: 8px;
  transition: background-color .2s ease;
}
.tree-node:hover {
  background: var(--fill-color);
}
.node-icon { margin-right: 4px; color: var(--ink-3); }
.node-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.server-info {
  margin-left: 6px;
  font-size: 12px;
  color: var(--ink-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>