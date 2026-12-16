<script setup>
import {enabled as backgroundEnabled, opacity as backgroundOpacity, applyOpacityToPreset, imageName, uploadBackground} from '@/utils/background'
const uploadingBackground = ref(false)
async function selectBackground() {
  if (uploadingBackground.value) return
  uploadingBackground.value = true
  try { await uploadBackground() }
  catch (error) { ElMessage.error('背景图片保存失败：' + (error.message || error)) }
  finally { uploadingBackground.value = false }
}
import ReleaseHistory from '@/components/ReleaseHistory.vue'
import {showImageHash} from '@/utils/display-options'
import {ref, reactive, onMounted, watch} from 'vue'
import {ElMessage} from 'element-plus'
import {api} from '@/api'
import {useAppStore} from '@/store'
import {applyTheme, THEMES, getStoredTheme} from '@/theme'

import {useRoute} from 'vue-router'
import {BrowserOpenURL} from '../../../wailsjs/runtime/runtime'
import {currentVersion as version, isNewerVersion, repositoryURL} from '@/utils/updates'
const route = useRoute()
const activeTab = ref('general')
const releases = ref([])
const latest = ref('')
const updating = ref(false)
const updateStatus = ref('')
watch(() => [route.query.tab,route.query.version], ([tab,tag]) => {
  if (tab !== 'updates') return
  activeTab.value = 'updates'
  if (typeof tag === 'string' && isNewerVersion(tag)) {
    latest.value = tag
    updateStatus.value = '发现新版本 ' + tag
  }
}, {immediate:true})
async function checkUpdate() {
  updating.value = true
  latest.value = ''
  try {
    const [tag, records] = await Promise.all([window.go.main.App.LatestVersion(), window.go.main.App.RecentVersions()])
    releases.value = records
    const newer = isNewerVersion(tag)
    if (newer) latest.value = tag
    updateStatus.value = newer ? '发现新版本 ' + tag : '当前已是最新版本'
  } catch (error) { updateStatus.value = '检查失败：' + error }
  finally { updating.value = false }
}
const portable = ref(false)
async function downloadUpdate() {
  updating.value = true
  try {
    const path = await window.go.main.App.DownloadUpdatePackage(latest.value,portable.value)
    if (path) updateStatus.value = '更新包已保存到 ' + path
  } catch (error) { updateStatus.value = '下载失败：' + error }
  finally { updating.value = false }
}
const appStore = useAppStore()
const settings = reactive({maxConcurrent: 5, uploadTimeout: 300, commandTimeout: 30, theme: 'light'})
const rootCacheMinutes = ref(0)
const rootCacheSaving = ref(false)
async function saveRootCache(){rootCacheSaving.value=true;try{await window.go.main.App.SetRootCacheMinutes(rootCacheMinutes.value);ElMessage.success('临时 root 权限缓存时间已保存')}catch(e){ElMessage.error(String(e))}finally{rootCacheSaving.value=false}}
const masterSet = ref(false)
const pwDialog = ref(false)
const pw = reactive({old: '', p1: '', p2: ''})
const saving = ref(false)
const configDir = ref('')
const configDirExists = ref(false)
const openingDir = ref(false)

// ---- AI 设置 ----
// 只支持 OpenAI 兼容接口：不做服务商预设，填 Key + 模型就能用；
// 接口地址留空时后端会自动用官方地址（这里只是把默认值展示出来）。
const AI_DEFAULT_BASE = 'https://api.openai.com/v1'
const ai = reactive({
  baseURL: '', apiKey: '', apiKeySet: false, model: '',
  maxRounds: 20, timeout: 60, contextLines: 200
})
const modelOptions = ref([])
const modelsLoading = ref(false)
async function fetchModels() {
 modelsLoading.value = true
 try { modelOptions.value = await window.go.main.App.ListAIModels(ai.baseURL, ai.apiKey); if (!modelOptions.value.length) ElMessage.info('接口没有返回模型，可手动填写') }
 catch(e) { ElMessage.error(String(e)) } finally { modelsLoading.value = false }
}
const aiSaving = ref(false)
const aiTesting = ref(false)
const aiTestMsg = ref('')
const aiTestOk = ref(false)

async function loadAI() {
  try {
    const s = await api.getAISettings()
    Object.assign(ai, s, {apiKey: ''}) // Key 不回传明文，输入框留空表示"不修改"
  } catch (e) {
    /* 未配置时忽略 */
  }
}

async function saveAI() {
  aiSaving.value = true
  aiTestMsg.value = ''
  try {
    await api.saveAISettings({...ai})
    ElMessage.success('AI 设置已保存')
    await loadAI()
  } catch (e) {
    ElMessage.error('保存失败：' + e)
  } finally {
    aiSaving.value = false
  }
}

async function testAI() {
  aiTesting.value = true
  aiTestMsg.value = ''
  try {
    const r = await api.testAIConnection()
    aiTestOk.value = !!r.ok
    if (r.ok) {
      aiTestMsg.value = `✅ 连通成功 · 模型 ${r.model || '—'} · ${r.latencyMs}ms`
    } else {
      // 失败时把状态码与响应体原样带出来，用户才分得清是 Key、地址还是模型名的问题
      aiTestMsg.value = '❌ ' + (r.message || '失败')
    }
  } catch (e) {
    aiTestOk.value = false
    aiTestMsg.value = '❌ ' + e
  } finally {
    aiTesting.value = false
  }
}

async function load() {
 rootCacheMinutes.value = await window.go.main.App.GetRootCacheMinutes()
  const s = await api.getSettings()
  Object.assign(settings, s)
  // 主题以本地持久化值为准（可在解锁前生效），数据库仅作同步
  settings.theme = getStoredTheme()
  masterSet.value = await api.isMasterPasswordSet()
  try {
    const info = await api.getConfigDirInfo()
    configDir.value = (info && info.dir) || ''
    configDirExists.value = !!(info && info.exists)
  } catch (e) {
    configDir.value = ''
  }
  await loadAI()
}
onMounted(load)

// 在系统文件管理器中打开配置文件（数据库）所在目录
async function openConfigDir() {
  openingDir.value = true
  try {
    const dir = await api.openConfigDir()
    ElMessage.success('已打开配置目录：' + dir)
  } catch (e) {
    ElMessage.error('打开配置目录失败：' + e)
  } finally {
    openingDir.value = false
  }
}

function onThemeChange() {
  applyTheme(settings.theme)
  save()
}

async function save() {
  saving.value = true
  try {
    await api.saveSettings({...settings})
    ElMessage.success('设置已保存')
  } catch (e) {
    ElMessage.error('保存失败：' + e)
  } finally {
    saving.value = false
  }
}

function openPwDialog() {
  pw.old = ''
  pw.p1 = ''
  pw.p2 = ''
  pwDialog.value = true
}

async function setPassword() {
  if (pw.p1.length < 6) { ElMessage.warning('主密码至少 6 位'); return }
  if (pw.p1 !== pw.p2) { ElMessage.error('两次密码不一致'); return }
  try {
    if (masterSet.value) {
      if (!pw.old) { ElMessage.warning('请输入当前主密码'); return }
      // 重置会先用旧密钥解出已存密码 / AI Key、再用新密钥重新加密，不会丢
      const res = await appStore.changePassword(pw.old, pw.p1)
      const n = (res && res.reencrypted) || 0
      const failed = (res && res.failed) || 0
      ElMessage.success(`${n} 台服务器的密码已用新主密码重新加密`)
      if (res && res.aiKeyReencrypted) {
        ElMessage.success('AI API Key 已用新主密码重新加密')
      }
      if (failed > 0) {
        ElMessage.warning(`${failed} 台服务器的密码解不开（历史密文），已原样保留，请在服务器列表里重新填写密码`)
      }
      if (res && res.aiKeyFailed) {
        ElMessage.warning('AI API Key 解不开（历史密文），请在上方 AI 设置里重新填写')
      }
    } else {
      await appStore.setPassword(pw.p1)
      ElMessage.success('主密码设置成功')
    }
    masterSet.value = true
    pwDialog.value = false
  } catch (e) {
    ElMessage.error('操作失败：' + e)
  }
}
</script>

<template>
  <div class="page-container"><el-tabs v-model="activeTab">
    <el-tab-pane name="general" label="常规"><div class="card">
      <el-form label-width="165px" class="mt-12">
        <el-form-item label="最大并发数">
          <el-input-number v-model="settings.maxConcurrent" :min="1" :max="20" />
        </el-form-item>
        <el-form-item label="上传超时(秒)">
          <el-input-number v-model="settings.uploadTimeout" :min="60" :max="3600" />
        </el-form-item>
        <el-form-item label="命令超时(秒)">
          <el-input-number v-model="settings.commandTimeout" :min="5" :max="300" />
        </el-form-item>
        <el-form-item label="容器列表"><el-checkbox v-model="showImageHash">显示镜像短 hash</el-checkbox></el-form-item>
        <el-form-item label="自定义背景">
          <el-switch v-model="backgroundEnabled" :disabled="!imageName" aria-label="启用自定义背景" />
          <el-button style="margin:0 12px" :loading="uploadingBackground" @click="selectBackground">{{ imageName ? '更换图片' : '选择图片' }}</el-button>
          <span class="text-muted">{{ imageName || 'JPG / PNG / WebP' }}</span>
        </el-form-item>
        <el-form-item label="背景图片不透明度">
          <el-slider v-model="backgroundOpacity" style="width:min(220px,50%)" :disabled="!backgroundEnabled && !applyOpacityToPreset" aria-label="背景图片不透明度" />
          <span style="margin:0 16px">{{ backgroundOpacity }}%</span>
          <el-checkbox v-model="applyOpacityToPreset">对预设背景生效</el-checkbox>
        </el-form-item>
        <el-form-item label="主题">
          <el-select v-model="settings.theme" style="width: 200px" @change="onThemeChange">
            <el-option v-for="t in THEMES" :key="t.name" :label="t.label" :value="t.name">
              <span class="theme-option">
                <i class="theme-dot" :class="'theme-dot--' + t.name" />
                {{ t.label }}
              </span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="saving" @click="save">保存设置</el-button>
          <el-tooltip
            :content="configDir ? `配置文件目录：${configDir}` : '打开配置文件所在目录'"
            placement="top"
          >
            <el-button :loading="openingDir" @click="openConfigDir">
              <el-icon><FolderOpened /></el-icon>&nbsp;打开配置文件目录
            </el-button>
          </el-tooltip>
        </el-form-item>
        <el-form-item v-if="configDir" label="配置文件目录">
          <span class="mono cfg-path" :class="{missing: !configDirExists}">{{ configDir }}</span>
        </el-form-item>
      </el-form>
    </div>

    </el-tab-pane><el-tab-pane label="AI 助手"><div class="card">
      <el-form label-width="165px" class="mt-12">
        <el-form-item label="openAPI地址">
          <el-input v-model="ai.baseURL" :placeholder="AI_DEFAULT_BASE" style="width: 420px" />
        </el-form-item>

        <el-form-item label="API Key">
          <el-input
            v-model="ai.apiKey"
            type="password"
            show-password
            style="width: 420px"
            :placeholder="ai.apiKeySet ? '已保存（留空表示不修改）' : 'sk-xxxxxxxx'"
          />
        </el-form-item>

        <el-form-item label="模型">
          <el-select v-model="ai.model" filterable allow-create default-first-option placeholder="选择或输入模型" style="width:260px"><el-option v-for="m in modelOptions" :key="m" :value="m" :label="m" /></el-select>
          <el-button :loading="modelsLoading" @click="fetchModels" style="margin-left:8px">获取模型</el-button>
        </el-form-item>

        <el-form-item label="接管最大轮数">
          <el-input-number v-model="ai.maxRounds" :min="1" :max="100" />
        </el-form-item>

        <el-form-item label="请求超时(秒)">
          <el-input-number v-model="ai.timeout" :min="5" :max="600" />
        </el-form-item>

        <el-form-item label="终端上下文行数">
          <el-input-number v-model="ai.contextLines" :min="20" :max="2000" :step="50" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="aiSaving" @click="saveAI">保存 AI 设置</el-button>
          <el-button :loading="aiTesting" @click="testAI">
            <el-icon><Connection /></el-icon>&nbsp;测试连通
          </el-button>
          <span v-if="aiTestMsg" class="test-msg" :class="{ok: aiTestOk}">{{ aiTestMsg }}</span>
        </el-form-item>
      </el-form>
    </div>

    </el-tab-pane><el-tab-pane label="安全"><div class="card">
      <el-form label-width="165px" class="mt-12"><el-form-item label="临时 root 权限缓存时间"><el-select v-model="rootCacheMinutes" style="width:230px"><el-option :value="0" label="退出软件前一直有效"/><el-option :value="10" label="10 分钟"/><el-option :value="60" label="60 分钟"/></el-select><el-button :loading="rootCacheSaving" @click="saveRootCache" style="margin-left:8px">保存</el-button></el-form-item><div class="text-muted">按服务器分别缓存，仅保存在内存。时限从授权成功开始计算；修改配置后立即按新时限判断。锁定应用也会清除授权，已运行的终端不会因缓存到期被强制关闭。</div></el-form>
      <div class="flex-between mt-12">
        <div class="sec-info">
          <div>主密码状态：
            <el-tag :type="masterSet ? 'success' : 'warning'">{{ masterSet ? '已设置' : '未设置' }}</el-tag>
            <el-tag v-if="appStore.locked" type="info" class="ml-6">已锁定</el-tag>
          </div>
          <div class="text-muted mt-12">
            主密码用于加密保存服务器登录密码与 AI API Key。未设置时，仍以本机密钥加密存放在本地数据库中，
            重启后照常可用，不会丢失；设置或重置主密码后会改用主密码派生密钥重新加密，安全性更高。
          </div>
        </div>
        <el-button type="primary" @click="openPwDialog">{{ masterSet ? '重置主密码' : '设置主密码' }}</el-button>
      </div>
    </div>

    </el-tab-pane>
    <el-tab-pane name="updates" label="版本与更新"><div class="card">
      <el-form label-width="165px"><el-form-item label="当前版本">v{{ version }}</el-form-item>
      <el-form-item label="GitHub 仓库"><el-link type="primary" :href="repositoryURL" @click.prevent="BrowserOpenURL(repositoryURL)">INDEXxiaoxia / Xx1ServerManager2&nbsp;<el-icon><TopRight /></el-icon></el-link></el-form-item>
      <el-form-item label="在线更新"><el-button :loading="updating" @click="checkUpdate">检查更新</el-button>
      <el-dropdown v-if="latest" split-button type="primary" :disabled="updating" @click="downloadUpdate" @command="v => portable = v === 'portable'">下载 {{ latest }} {{ portable ? '免安装版' : '安装版' }}<template #dropdown><el-dropdown-menu><el-dropdown-item command="installer">安装版</el-dropdown-item><el-dropdown-item command="portable">免安装版</el-dropdown-item></el-dropdown-menu></template></el-dropdown></el-form-item>
      <el-form-item v-if="updateStatus">{{ updateStatus }}</el-form-item></el-form>
      <ReleaseHistory v-if="releases.length" :records="releases" :version="version" />
    </div></el-tab-pane></el-tabs>
    <el-dialog :close-on-click-modal="false" :close-on-press-escape="false" v-model="pwDialog" :title="masterSet ? '重置主密码' : '设置主密码'" width="440px">
      <el-form label-width="90px">
        <el-form-item v-if="masterSet" label="当前密码">
          <el-input v-model="pw.old" type="password" show-password placeholder="当前主密码" />
        </el-form-item>
        <el-form-item label="新主密码"><el-input v-model="pw.p1" type="password" show-password /></el-form-item>
        <el-form-item label="确认密码"><el-input v-model="pw.p2" type="password" show-password /></el-form-item>
      </el-form>
      <p v-if="masterSet" class="dialog-hint">
        重置后已保存的服务器密码与 AI API Key 会用新主密码重新加密，不会丢失。
      </p>
      <template #footer>
        <el-button @click="pwDialog = false">取消</el-button>
        <el-button type="primary" @click="setPassword">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.card { max-width: 850px; }
.card :deep(.el-input), .card :deep(.el-select) {max-width:100%;}

.test-msg {
  margin-left: 12px;
  font-size: 12px;
  color: var(--red);
  word-break: break-all;
}
.test-msg.ok {
  color: var(--green);
}
.card-title {
  position: relative;
  display: inline-block;
  padding-left: 12px;
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}
.card-title::before {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 14px;
  border-radius: 999px;
  background: linear-gradient(180deg, var(--blue), var(--pink));
}
.theme-option {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.theme-dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  display: inline-block;
  flex-shrink: 0;
}
.theme-dot--light {
  background: linear-gradient(135deg, #F5F4F1, #D9D5CC);
  border: 1px solid #B8B4AA;
}
.theme-dot--dark {
  background: linear-gradient(135deg, #3A3B44, #1D1E24);
  border: 1px solid #555760;
}
.theme-dot--sakura { background:linear-gradient(135deg,#956da8 50%,#f3c4d4 50%); }
.theme-dot--gemini {
  background: conic-gradient(from 120deg, #74D8FF, #8E9BFF, #C084FC, #F25C8E, #F5B731, #74D8FF);
  border: 1.5px solid #E8C57B;
  box-shadow: 0 0 8px rgba(192, 132, 252, .68), 0 0 4px rgba(245, 183, 49, .55);
}
.theme-dot--cyber {
  background: radial-gradient(circle at 30% 30%, #21E6FF, #0B0F1A 60%);
  border: 1px solid #21E6FF;
  box-shadow: 0 0 6px rgba(33, 230, 255, .6);
}
.mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
.ml-6 { margin-left: 6px; }
.sec-info { max-width: 620px; }
.dialog-hint {
  margin: -4px 0 0 90px;
  font-size: 12px;
  color: var(--ink-3);
  line-height: 1.7;
}
.cfg-path {
  font-size: 12px;
  color: var(--ink-2);
  word-break: break-all;
}
.cfg-path.missing { color: var(--red); }
</style>