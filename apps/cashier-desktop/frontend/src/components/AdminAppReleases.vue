<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LoaderCircle, Package, Upload } from '@lucide/vue'
import { DsButton } from '@/design-system/components'
import { desktop } from '@/api/desktop'
import { messageOf } from '@/lib/errors'
import { renderMarkdown } from '@/lib/markdown'
import type { AppReleaseDTO } from '@/types/desktop'

// 平台超管版本发布：选更新包直传文件服务，版本号后端自动生成，说明支持 Markdown。
// 发布后服务端广播全部在线收银台弹更新提示，无需重启服务。
const releases = ref<AppReleaseDTO[]>([])
const notes = ref('')
const loading = ref(false)
const publishing = ref(false)
const error = ref('')
const notice = ref('')
const latest = computed(() => releases.value[0] ?? null)
const notesHtml = computed(() => renderMarkdown(notes.value))

function formatSize(size: number) {
  if (!size) return '—'
  if (size >= 1024 * 1024) return `${(size / 1024 / 1024).toFixed(1)} MB`
  return `${Math.max(1, Math.round(size / 1024))} KB`
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    releases.value = await desktop.listAppReleases()
  } catch (cause) {
    error.value = messageOf(cause, '版本列表加载失败。')
  } finally {
    loading.value = false
  }
}

async function publish() {
  if (publishing.value) return
  publishing.value = true
  error.value = ''
  notice.value = ''
  try {
    const release = await desktop.uploadDesktopRelease(notes.value.trim())
    if (!release.version) return // 用户取消选文件
    notice.value = `已发布 v${release.version}，在线收银台将收到更新提示。`
    notes.value = ''
    await load()
  } catch (cause) {
    error.value = messageOf(cause, '发布失败，请重试。')
  } finally {
    publishing.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="grid gap-4 p-5">
    <div class="rounded-ds-lg border border-solid border-border bg-surface p-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="m-0 flex items-center gap-2 text-base font-semibold text-fg"><Package :size="18" />桌面端版本发布</h2>
          <p class="m-0 mt-1 text-sm text-fg-muted">
            当前最新版本：<strong v-if="latest" class="text-fg">v{{ latest.version }}</strong><span v-else>尚未发布</span>
            · 版本号发布时后端自动生成（补丁号 +1）
          </p>
        </div>
        <DsButton :disabled="publishing" @click="publish">
          <LoaderCircle v-if="publishing" :size="15" class="animate-spin motion-reduce:animate-none" />
          <Upload v-else :size="15" />
          {{ publishing ? '上传发布中…' : '选择更新包并发布' }}
        </DsButton>
      </div>
      <div class="mt-4 grid gap-4 lg:grid-cols-2">
        <label class="grid gap-1.5 text-sm text-fg">
          版本说明（Markdown）
          <textarea
            v-model="notes"
            rows="8"
            placeholder="## 本次更新&#10;- 修复了…&#10;- 新增了…"
            class="w-full resize-y rounded-ds-md border border-solid border-border bg-background px-3 py-2 font-mono text-sm text-fg outline-none focus:border-primary"
          />
        </label>
        <div class="grid content-start gap-1.5 text-sm text-fg">
          <span>预览</span>
          <div
            class="release-notes min-h-40 rounded-ds-md border border-solid border-border bg-background px-3 py-2 text-sm text-fg"
            v-html="notesHtml || '<p class=&quot;text-fg-muted&quot;>填写说明后在此预览，收银台更新弹窗会显示这段内容。</p>'"
          />
        </div>
      </div>
      <p v-if="notice" class="m-0 mt-3 text-sm text-success">{{ notice }}</p>
      <p v-if="error" class="m-0 mt-3 text-sm text-danger">{{ error }}</p>
    </div>

    <div class="overflow-hidden rounded-ds-lg border border-solid border-border bg-surface">
      <div class="border-b border-solid border-border px-5 py-3 text-sm font-semibold text-fg">发布历史</div>
      <p v-if="loading" class="m-0 px-5 py-6 text-sm text-fg-muted">加载中…</p>
      <p v-else-if="!releases.length" class="m-0 px-5 py-6 text-sm text-fg-muted">还没有发布记录，上传第一个更新包后桌面端即可在线更新。</p>
      <ul v-else class="m-0 list-none divide-y divide-border p-0">
        <li v-for="release in releases" :key="release.id" class="grid gap-1 px-5 py-3">
          <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <strong class="text-fg">v{{ release.version }}</strong>
            <span class="text-sm text-fg-muted">{{ release.fileName }} · {{ formatSize(release.fileSize) }}</span>
            <span class="text-xs text-fg-muted">{{ new Date(release.createdAt).toLocaleString('zh-CN') }}</span>
          </div>
          <div v-if="release.releaseNotes" class="release-notes text-sm text-fg-muted" v-html="renderMarkdown(release.releaseNotes)" />
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.release-notes :deep(p) { margin: 0.25rem 0; }
.release-notes :deep(ul) { margin: 0.25rem 0; padding-left: 1.1rem; }
.release-notes :deep(h3), .release-notes :deep(h4), .release-notes :deep(h5) { margin: 0.5rem 0 0.25rem; font-size: 0.95rem; }
.release-notes :deep(code) { font-family: ui-monospace, monospace; font-size: 0.85em; }
</style>
