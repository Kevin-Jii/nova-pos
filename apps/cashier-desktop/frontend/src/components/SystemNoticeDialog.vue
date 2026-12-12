<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { Download, LoaderCircle, RefreshCw } from '@lucide/vue'
import { DsButton, DsDialog } from '@/design-system/components'
import { desktop } from '@/api/desktop'
import { messageOf } from '@/lib/errors'
import { renderMarkdown } from '@/lib/markdown'
import { useCashierStore } from '@/stores/cashier'
import type { UpdateCheckDTO } from '@/types/desktop'

// 全局系统通知：服务重启（订阅推送 system_restarted）弹窗提示重新登录；
// 桌面有新版本（推送 update_available 或启动检查）弹窗提示在线更新。
const cashier = useCashierStore()
const appVersion = ref('')
const restartOpen = ref(false)
const expiredOpen = ref(false)
const update = ref<UpdateCheckDTO | null>(null)
const downloading = ref(false)
const downloadError = ref('')
const downloadedPath = ref('')
let off: (() => void) | undefined

function handleStoreEvent(raw: unknown) {
  const data = (raw as { data?: unknown })?.data ?? raw
  const eventType = Array.isArray(data) ? String(data[0] ?? '') : String(data ?? '')
  if (eventType === 'system_restarted') {
    restartOpen.value = true
    return
  }
  if (eventType === 'session_expired') {
    expiredOpen.value = true
    return
  }
  if (eventType.startsWith('update_available:')) {
    try {
      const parsed = JSON.parse(eventType.slice('update_available:'.length)) as UpdateCheckDTO
      if (parsed.hasUpdate) update.value = parsed
    } catch { /* 忽略损坏的更新事件 */ }
  }
}

async function relogin() {
  restartOpen.value = false
  expiredOpen.value = false
  await cashier.logout()
}

async function downloadUpdate() {
  if (!update.value || downloading.value) return
  downloading.value = true
  downloadError.value = ''
  try {
    downloadedPath.value = await desktop.downloadUpdate(update.value.downloadUrl)
  } catch (cause) {
    downloadError.value = messageOf(cause, '更新包下载失败，请稍后重试。')
  } finally {
    downloading.value = false
  }
}

onMounted(() => {
  off = Events.On('nova:store-event', handleStoreEvent)
  void desktop.getAppVersion().then((version) => { appVersion.value = version }).catch(() => undefined)
  void desktop.checkForUpdate().then((result) => {
    if (result.hasUpdate) update.value = result
  }).catch(() => undefined)
})
onUnmounted(() => off?.())
</script>

<template>
  <span v-if="appVersion" class="pointer-events-none fixed bottom-2 right-3 z-30 text-[11px] tabular-nums text-fg-muted">
    Nova POS v{{ appVersion }}
  </span>

  <DsDialog v-model="restartOpen" title="系统有更新" width="24rem" hide-footer>
    <div class="grid gap-4">
      <p class="m-0 text-sm text-fg">系统有更新，请重新登录。</p>
      <div class="flex justify-end gap-2">
        <DsButton variant="secondary" @click="restartOpen = false">稍后</DsButton>
        <DsButton @click="relogin"><RefreshCw :size="15" />重新登录</DsButton>
      </div>
    </div>
  </DsDialog>

  <DsDialog v-model="expiredOpen" title="登录已过期" width="24rem" hide-footer>
    <div class="grid gap-4">
      <p class="m-0 text-sm text-fg">token 已过期，请重新登录。</p>
      <div class="flex justify-end gap-2">
        <DsButton @click="relogin"><RefreshCw :size="15" />重新登录</DsButton>
      </div>
    </div>
  </DsDialog>

  <DsDialog
    :model-value="update !== null"
    title="发现新版本"
    width="26rem"
    hide-footer
    @update:model-value="(open) => { if (!open && !downloading) update = null }"
  >
    <div v-if="update" class="grid gap-4">
      <p class="m-0 text-sm text-fg">
        桌面端有新版本 <strong>v{{ update.latestVersion }}</strong>（当前 v{{ update.currentVersion }}）。
      </p>
      <div v-if="update.releaseNotes" class="release-notes max-h-56 overflow-y-auto text-sm text-fg-muted" v-html="renderMarkdown(update.releaseNotes)" />
      <p v-if="downloadedPath" class="m-0 break-all text-sm text-success">更新包已下载到 {{ downloadedPath }}，关闭收银台后运行安装即可。</p>
      <p v-if="downloadError" class="m-0 text-sm text-danger">{{ downloadError }}</p>
      <div class="flex justify-end gap-2">
        <DsButton variant="secondary" :disabled="downloading" @click="update = null">稍后</DsButton>
        <DsButton :disabled="downloading || Boolean(downloadedPath)" @click="downloadUpdate">
          <LoaderCircle v-if="downloading" :size="15" class="animate-spin motion-reduce:animate-none" />
          <Download v-else :size="15" />
          {{ downloading ? '下载中…' : '立即更新' }}
        </DsButton>
      </div>
    </div>
  </DsDialog>
</template>

<style scoped>
.release-notes :deep(p) { margin: 0.25rem 0; }
.release-notes :deep(ul) { margin: 0.25rem 0; padding-left: 1.1rem; }
.release-notes :deep(h3), .release-notes :deep(h4), .release-notes :deep(h5) { margin: 0.5rem 0 0.25rem; font-size: 0.95rem; color: inherit; }
.release-notes :deep(code) { font-family: ui-monospace, monospace; font-size: 0.85em; }
</style>
