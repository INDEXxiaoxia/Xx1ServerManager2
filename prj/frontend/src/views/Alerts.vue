<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import {ElMessage} from 'element-plus'
import {modal} from '@/utils/modal'
import { useServerStore } from '@/store'
import {groupIdOf, groupNameOf} from '@/utils/groups'
const api = window.go.main.App,
  store = useServerStore()
const tab = ref('rules'),
  rules = ref([]),
  channels = ref([]),
  logs = ref([]),
  options = ref(null)
const conditions = ref({})
const dialog = ref(''),
  rule = ref({}),
  channel = ref({}),
  targets = ref([]),
  loading = ref(false),
  pending = ref(''),
  single = ref('')
const names = computed(() =>
  Object.fromEntries(store.servers.map((s) => [s.id, s.name])),
)
const serverOptions = computed(() => store.servers.map(server => ({
  id: server.id,
  label: server.name + '（' + groupNameOf(store.groups, groupIdOf(server)) + '）'
})))
let timer,
  sequence = 0
const changingVisibility = ref(false)
async function setVisible(visible) {
  changingVisibility.value = true
  try {
    await api.SetAlertWidgetVisible(visible)
    options.value.Widget = visible
  } catch (error) {
    ElMessage.error(String(error))
  } finally {
    changingVisibility.value = false
  }
}
const changingAppearance = ref(false)
const widgetBusy = computed(() => changingAppearance.value || changingVisibility.value || !!pending.value || !!choosingImage.value)
async function applyAppearance(change) {
  changingAppearance.value = true
  try {
    const next = {...options.value, ...change}
    await api.SetAlertWidgetAppearance(next.WidgetSize || 'large', next.Custom, next.NormalImage || '', next.AlarmImage || '')
    Object.assign(options.value, change)
  } catch (error) { ElMessage.error(String(error)) }
  finally { changingAppearance.value = false }
}
async function reload(initial = false) {
  const data = await api.AlertDashboard()
  rules.value = data.rules || []
  conditions.value = data.conditions || {}
  channels.value = data.channels || []
  logs.value = data.logs || []
  if (initial || !options.value) options.value = data.options
}
async function action(key, fn, success) {
  if (pending.value) return
  pending.value = key
  try {
    await fn()
    await reload()
    if (success) ElMessage.success(success)
  } catch (e) {
    if (e !== 'cancel' && e !== 'close') ElMessage.error(String(e))
  } finally {
    pending.value = ''
  }
}
onMounted(async () => {
  try {
    await Promise.all([store.init(), reload(true)])
  } catch (e) {
    ElMessage.error(String(e))
  }
})
watch(tab, (v) => {
  clearInterval(timer)
  if (v === 'logs') {
    reload().catch((e) => ElMessage.error(String(e)))
    timer = setInterval(() => reload().catch(() => {}), 5000)
  }
})
onBeforeUnmount(() => {
  clearInterval(timer)
  sequence++
})
function editRule(row) {
  rule.value = row
    ? JSON.parse(JSON.stringify(row))
    : {
        ID: '',
        Name: '',
        Enabled: true,
        Kind: '系统',
        Metric: 'CPU',
        Threshold: 85,
        Count: 1,
        Target: '',
        Servers: [],
        Channels: [],
        Mounts: [],
      }
  single.value = rule.value.Servers[0] || ''
  dialog.value = 'rule'
}
function clearChannelCredentials() { channel.value.Address = ''; channel.value.Secret = '' }
function editChannel(row) {
  channel.value = row
    ? { ...row }
    : {
        ID: '',
        Name: '',
        Kind: '钉钉',
        Address: '',
        Secret: '',
        User: '',
        Recipient: '',
      }
  dialog.value = 'channel'
}
const targetKind = computed(() =>
  rule.value.Kind === '系统' && rule.value.Metric?.startsWith('磁盘')
    ? '磁盘'
    : ['进程', '容器'].includes(rule.value.Kind)
      ? rule.value.Kind
      : '',
)
watch(
  () => [dialog.value, targetKind.value, ...(rule.value.Servers || [])],
  async () => {
    const seq = ++sequence
    targets.value = []
    loading.value = false
    if (
      dialog.value !== 'rule' ||
      !targetKind.value ||
      !rule.value.Servers.length
    )
      return
    loading.value = true
    try {
      const lists = await Promise.all(
        rule.value.Servers.map((id) => api.AlertTargets(id, targetKind.value)),
      )
      if (seq === sequence)
        targets.value = [...new Set(lists.flatMap((v) => v || []))]
    } catch (e) {
      if (seq === sequence)
        ElMessage.warning('读取候选项失败，可手动输入名称。' + String(e))
    } finally {
      if (seq === sequence) loading.value = false
    }
  },
)
function changeKind() {
  rule.value.Target = ''
  rule.value.Mounts = []
  if (rule.value.Kind === '进程') {
    rule.value.Servers = rule.value.Servers.slice(0, 1)
    single.value = rule.value.Servers[0] || ''
  }
}
async function save() {
  await action(
    'save',
    async () => {
      if (dialog.value === 'rule') await api.SaveAlertRule(rule.value)
      else await api.SaveAlertChannel(channel.value)
      dialog.value = ''
    },
    '已保存',
  )
}
function remove(row, kind) {
  action('remove', async () => {
    await modal.confirm('确定删除「' + row.Name + '」？', '确认删除', {
      type: 'warning',
    })
    await api[kind === 'rule' ? 'DeleteAlertRule' : 'DeleteAlertChannel'](
      row.ID,
    )
  })
}
const choosingImage = ref('')
async function chooseImage(key) {
  if (choosingImage.value) return
  choosingImage.value = key
  try {
    const preview = await api.ChooseAlertWidgetImage()
    if (preview) await applyAppearance({[key]: 'data:image/png;base64,' + preview.data})
  } catch (error) {
    ElMessage.error(String(error))
  } finally {
    choosingImage.value = ''
  }
}
</script>
<template>
  <section class="page-container alerts">
    <el-tabs v-model="tab">
      <el-tab-pane label="报警规则" name="rules">
        <header>
          <strong
            >报警规则 <small>{{ rules.length }}</small></strong
          ><el-button type="primary" @click="editRule()">新增规则</el-button>
        </header>
        <el-table :data="rules" empty-text="暂无报警规则">
          <el-table-column prop="Name" label="规则名称" min-width="155" show-overflow-tooltip />
          <el-table-column prop="Kind" label="规则类型" width="86" />
          <el-table-column label="触发条件" min-width="204" show-overflow-tooltip>
            <template #default="{row}">{{ conditions[row.ID] }}</template>
          </el-table-column>
          <el-table-column label="服务器" min-width="184">
            <template #default="{row}">
              <div class="server-chips">
                <span class="server-chip" v-for="id in row.Servers.slice(0,2)" :key="id" :title="names[id] || id">{{ names[id] || id }}</span>
                <el-popover v-if="row.Servers.length > 2" trigger="click" placement="bottom-start" :width="260">
                  <template #reference><el-button size="small" text type="primary" :aria-label="'查看全部 '+row.Servers.length+' 台服务器'">+{{row.Servers.length-2}} 更多</el-button></template>
                  <strong>服务器 · {{ row.Servers.length }} 台</strong>
                  <ul class="server-popover-list"><li v-for="id in row.Servers" :key="id">{{ names[id] || id }}</li></ul>
                </el-popover>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="80"
            ><template #default="{ row }"
              ><el-tag :type="row.Enabled ? 'success' : 'info'">{{
                row.Enabled ? '已启用' : '已停用'
              }}</el-tag></template
            ></el-table-column
          >
          <el-table-column label="操作" width="166">
            <template #default="{row}">
              <div class="list-row-actions">
                <el-button size="small" text type="primary" :loading="pending === row.ID"
                  @click="action(row.ID, () => api.RunAlertRule(row.ID), '执行完成')">执行</el-button>
                <el-button size="small" text type="primary" @click="editRule(row)">编辑</el-button>
                <el-dropdown trigger="click">
                  <el-button size="small" text class="more-btn">更多<el-icon class="el-icon--right"><ArrowDown /></el-icon></el-button>
                  <template #dropdown><el-dropdown-menu>
                    <el-dropdown-item @click="action('toggle', () => api.SaveAlertRule({...row, Enabled: !row.Enabled}))">{{ row.Enabled ? '停用' : '启用' }}</el-dropdown-item>
                    <el-dropdown-item divided @click="remove(row, 'rule')">删除</el-dropdown-item>
                  </el-dropdown-menu></template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column>
        </el-table></el-tab-pane
      >
      <el-tab-pane label="推送方式" name="channels"
        ><header>
          <strong
            >推送方式 <small>{{ channels.length }}</small></strong
          ><el-button type="primary" @click="editChannel()">新增方式</el-button>
        </header>
        <el-table :data="channels" empty-text="暂无推送方式"
          ><el-table-column prop="Name" label="名称" /><el-table-column
            prop="Kind"
            label="类型"
          /><el-table-column label="操作" width="166">
            <template #default="{row}">
              <div class="list-row-actions">
                <el-button size="small" text type="primary" :loading="pending === row.ID"
                  @click="action(row.ID, () => api.TestAlertChannel(row.ID), '测试消息已发送')">测试</el-button>
                <el-button size="small" text type="primary" @click="editChannel(row)">编辑</el-button>
                <el-dropdown trigger="click">
                  <el-button size="small" text class="more-btn">更多<el-icon class="el-icon--right"><ArrowDown /></el-icon></el-button>
                  <template #dropdown><el-dropdown-menu>
                    
                    <el-dropdown-item  @click="remove(row, 'channel')">删除</el-dropdown-item>
                  </el-dropdown-menu></template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column></el-table
        ></el-tab-pane
      >
      <el-tab-pane label="推送配置" name="options">
        <div v-if="options" class="config-grid">
          <section class="config-panel">
            <div class="panel-title"><el-icon><Timer /></el-icon><h3>任务调度</h3></div>
            <el-form label-position="top" class="schedule-form" @submit.prevent>
              <el-form-item label="执行间隔"><div class="minute-input"><el-input-number v-model="options.Interval" :min="1" :max="10080" controls-position="right" /><span>分钟</span></div></el-form-item>
              <el-form-item label="重复提醒间隔"><div class="minute-input"><el-input-number v-model="options.Quiet" :min="0" :max="10080" controls-position="right" /><span>分钟</span></div></el-form-item>
              <el-form-item label="检测执行失败"><el-select v-model="options.Retry"><el-option label="立即推送执行失败" :value="false" /><el-option label="重新执行 3 次后仍失败则推送" :value="true" /></el-select></el-form-item>
            </el-form>
            <div class="schedule-footer"><el-button type="primary" :loading="pending==='settings'" :disabled="widgetBusy" @click="action('settings',()=>api.SaveAlertOptions(options),'调度配置已保存')">保存调度配置</el-button></div>
          </section>
          <section class="config-panel widget-panel">
            <div class="panel-title"><el-icon><Monitor /></el-icon><h3>桌面悬浮窗</h3></div>
            <div class="widget-setting"><label for="widget-visible">是否显示</label><el-switch id="widget-visible" :model-value="options.Widget" :loading="changingVisibility" :disabled="widgetBusy" @change="setVisible" /></div>
            <div class="widget-setting size-setting"><span>悬浮窗尺寸</span>
              <el-radio-group :model-value="options.WidgetSize || 'large'" aria-label="悬浮窗尺寸" :disabled="widgetBusy" @change="value=>applyAppearance({WidgetSize:value})">
                <el-radio-button value="medium">中杯</el-radio-button><el-radio-button value="large">大杯</el-radio-button><el-radio-button value="xl">超大杯</el-radio-button>
              </el-radio-group>
            </div>
            <div class="widget-setting"><label for="widget-custom">使用自定义图片</label><el-switch id="widget-custom" :model-value="options.Custom" :disabled="widgetBusy" @change="value=>applyAppearance({Custom:value})" /></div>
            <div class="artwork-pair">
              <div v-for="[key,title] in [['NormalImage','正常图片'],['AlarmImage','报警图片']]" :key="key" class="artwork-item">
                <div class="artwork-thumb"><img v-if="options[key]" draggable="false" :src="options[key]" :alt="title" /><el-icon v-else><Picture /></el-icon></div>
                <div><strong>{{ title }}</strong><el-button link type="primary" :loading="choosingImage===key" :disabled="widgetBusy" @click="chooseImage(key)">{{ options[key] ? '更换图片' : '选择图片' }}</el-button></div>
              </div>
            </div>
          </section>
        </div>
      </el-tab-pane>
      <el-tab-pane label="告警日志" name="logs"
        ><header>
          <strong
            >告警日志 <small>{{ logs.length }} / 100</small></strong
          ><el-popconfirm
            title="清除全部告警日志？"
            @confirm="action('clear', () => api.ClearAlertLogs())"
            ><template #reference
              ><el-button :disabled="!logs.length"
                >清除全部</el-button
              ></template
            ></el-popconfirm
          >
        </header>
        <el-table :data="logs" empty-text="暂无告警记录"
          ><el-table-column
            prop="Time"
            label="时间"
            width="158" /><el-table-column
            prop="Kind"
            label="类型"
            width="65" /><el-table-column
            prop="Server"
            label="服务器" /><el-table-column
            prop="Rule"
            label="规则" /><el-table-column
            prop="Message"
            label="消息内容"
            min-width="170" /><el-table-column
            prop="Channel"
            label="推送方式" /><el-table-column
            prop="Status"
            label="发送状态" /></el-table
      ></el-tab-pane>
    </el-tabs>
    <el-dialog :close-on-click-modal="false" :close-on-press-escape="false"
      :model-value="!!dialog"
      :title="
        dialog === 'rule'
          ? (rule.ID ? '编辑' : '新增') + '报警规则'
          : (channel.ID ? '编辑' : '新增') + '推送方式'
      "
      width="min(540px,94vw)"
      @close="dialog = ''"
    >
      <el-form v-if="dialog === 'rule'" label-width="98px"
        ><el-form-item label="规则名称"
          ><el-input v-model="rule.Name" /></el-form-item
        ><el-form-item label="监测类型"
          ><el-radio-group v-model="rule.Kind" @change="changeKind"
            ><el-radio-button
              v-for="v in ['系统', '容器', '接口', '进程']"
              :key="v"
              :value="v"
              >{{ v }}</el-radio-button
            ></el-radio-group
          ></el-form-item
        >
        <el-form-item label="服务器"
          ><el-select
            v-if="rule.Kind === '进程'"
            v-model="single"
            @change="rule.Servers = [$event]"
            ><el-option
              v-for="s in serverOptions"
              :key="s.id"
              :label="s.label"
              :value="s.id" /></el-select
          ><el-select v-else v-model="rule.Servers" multiple collapse-tags
            ><el-option
              v-for="s in serverOptions"
              :key="s.id"
              :label="s.label"
              :value="s.id" /></el-select
        ></el-form-item>
        <template v-if="rule.Kind === '系统'"
          ><el-form-item label="监测指标"
            ><el-select v-model="rule.Metric"
              ><el-option
                v-for="v in ['CPU', '内存', '磁盘占用', '磁盘剩余']"
                :key="v"
                :value="v" /></el-select></el-form-item
          ><el-form-item v-if="targetKind === '磁盘'" label="挂载点"
            ><el-select
              v-model="rule.Mounts"
              multiple
              filterable
              allow-create
              default-first-option
              :loading="loading"
              ><el-option
                v-for="v in targets"
                :key="v"
                :value="v" /></el-select></el-form-item
          ><el-form-item label="报警阈值">
            <div class="threshold-field">
              <span>{{ rule.Metric === '磁盘剩余' ? '低于' : '超过' }}</span>
              <el-input-number v-model="rule.Threshold" :min="0" :max="rule.Metric === '磁盘剩余' ? 999999 : 100"
                :controls="false" :aria-label="rule.Metric === '磁盘剩余' ? '剩余容量阈值（GiB）' : '占用率阈值（百分比）'" />
              <span class="threshold-unit">{{ rule.Metric === '磁盘剩余' ? 'GiB' : '%' }}</span>
            </div></el-form-item
          ></template
        >
        <el-form-item v-else-if="rule.Kind === '接口'" label="接口地址"
          ><el-input
            v-model="rule.Target"
            placeholder="https://example.com/health" /></el-form-item
        ><el-form-item v-else :label="rule.Kind + '名称'"
          ><el-select
            v-model="rule.Target"
            filterable
            allow-create
            default-first-option
            :loading="loading"
            ><el-option v-for="v in targets" :key="v" :value="v" /></el-select
        ></el-form-item>
        <el-form-item label="连续次数"
          ><el-input-number
            v-model="rule.Count"
            :min="1"
            :max="1000" /></el-form-item
        ><el-form-item label="推送方式"
          ><el-select
            v-model="rule.Channels"
            multiple
            placeholder="选择已创建的推送方式"
            no-data-text="请先在推送方式页新增配置"
            ><el-option
              v-for="c in channels"
              :key="c.ID"
              :value="c.ID"
              :label="c.Name + ' · ' + c.Kind" /></el-select></el-form-item
      ></el-form>
      <el-form v-if="dialog === 'channel'" label-width="100px"
        ><el-form-item label="名称"
          ><el-input v-model="channel.Name" /></el-form-item
        ><el-form-item label="类型"
          ><el-radio-group
            v-model="channel.Kind"
            @change="clearChannelCredentials"
            ><el-radio-button
              v-for="v in ['钉钉', '飞书', '邮箱']"
              :key="v"
              :value="v"
              >{{ v }}</el-radio-button
            ></el-radio-group
          ></el-form-item
        >
        <el-form-item
          :label="channel.Kind === '邮箱' ? 'SMTP 服务器' : 'Webhook'"
          ><el-input
            v-model="channel.Address"
            :placeholder="
              channel.Kind === '邮箱'
                ? 'smtp.example.com:465'
                : channel.ID
                  ? '留空保留已保存的地址'
                  : 'HTTPS 机器人地址'
            " /></el-form-item
        ><template v-if="channel.Kind === '邮箱'"
          ><el-form-item label="发信邮箱"
            ><el-input v-model="channel.User" /></el-form-item
          ><el-form-item label="收信邮箱"
            ><el-input v-model="channel.Recipient" /></el-form-item></template
        ><el-form-item
          :label="channel.Kind === '邮箱' ? '邮箱授权码' : '签名密钥'"
          ><el-input
            v-model="channel.Secret"
            type="password"
            show-password
            :placeholder="
              channel.ID ? '留空保留已保存的密钥' : '按推送服务配置填写'
            " /></el-form-item
      ></el-form>
      <template #footer
        ><el-button @click="dialog = ''">取消</el-button
        ><el-button type="primary" :loading="pending === 'save'" @click="save"
          >保存</el-button
        ></template
      ></el-dialog
    >
  </section>
</template>
<style scoped>
.server-chips { display:flex; align-items:center; gap:5px; min-width:0; white-space:nowrap; }
.server-chip { min-width:0; overflow:hidden; text-overflow:ellipsis; border:1px solid var(--line); border-radius:5px; background:var(--panel-2); color:var(--ink-2); padding:1px 7px; line-height:20px; font-size:12px; }
.server-chips .el-button { flex:none; padding-inline:4px; }
.server-popover-list { max-height:240px; overflow:auto; padding:0; margin:6px 0 0; list-style:none; }
.server-popover-list li { padding:5px 0; overflow-wrap:anywhere; border-top:1px solid var(--line); }
.alerts header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 4px 0 16px;
}
.alerts small,
.muted {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.muted {
  margin-top: 4px;
  overflow-wrap: anywhere;
}
.threshold-field { display:inline-flex; align-items:center; border:1px solid var(--el-border-color); border-radius:var(--el-border-radius-base); overflow:hidden; background:var(--el-input-bg-color,var(--el-bg-color)); }
.threshold-field:focus-within { border-color:var(--el-color-primary); }
.threshold-field > span { padding:0 12px; color:var(--el-text-color-regular); }
.threshold-field > span:first-child { align-self:stretch; background:var(--el-fill-color-light); border-right:1px solid var(--el-border-color-lighter); }
.threshold-field :deep(.el-input-number) { width:85px; }
.threshold-field :deep(.el-input__wrapper) { box-shadow:none; background:transparent; }
.threshold-unit { font-variant-numeric:tabular-nums; font-weight:600; }
.config-grid { display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,345px),1fr));gap:16px;max-width:1040px;align-items:start; }
.config-panel { background:var(--card);border:1px solid var(--card-border);border-radius:14px;padding:18px 20px;color:var(--ink);min-width:0; }
.panel-title,.widget-setting,.artwork-item,.minute-input { display:flex;align-items:center; }
.panel-title { gap:10px;padding-bottom:14px;border-bottom:1px solid var(--line);margin-bottom:12px; }
.panel-title h3 { margin:0;font-size:16px; }
.panel-title .el-icon { padding:6px;border-radius:8px;background:var(--blue-soft);color:var(--blue-deep);width:30px;height:30px;box-sizing:border-box; }
.schedule-form { display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px; }
.schedule-form :deep(.el-form-item) { margin:0;min-width:0; }
.schedule-form :deep(.el-form-item:last-child) { grid-column:1/-1; }
.minute-input { width:100%;gap:7px;color:var(--ink-2);white-space:nowrap; }
.minute-input .el-input-number { flex:1;width:0;min-width:68px; }
.schedule-footer { margin-top:20px;padding-top:14px;border-top:1px solid var(--line);text-align:right; }
.widget-setting { justify-content:space-between;gap:10px;min-height:44px;flex-wrap:wrap; }
.size-setting { margin-bottom:10px;padding-bottom:12px;border-bottom:1px solid var(--line); }
.artwork-pair { display:grid;grid-template-columns:repeat(auto-fit,minmax(min(130px,100%),1fr));gap:10px;margin-top:8px; }
.artwork-item { gap:9px;padding:8px;border:1px solid var(--line);border-radius:9px; }
.artwork-item strong { display:block;font-size:13px; }
.artwork-thumb { display:grid;place-items:center;background:var(--el-fill-color-light);width:44px;height:44px;border-radius:6px;overflow:hidden;color:var(--ink-3);flex:none; }
.artwork-thumb img {width:100%;height:100%;object-fit:contain;}
</style>
