<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Checkbox } from '@/components/ui/checkbox'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { DsButton } from '@/design-system/components'
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, LoaderCircle, Wallet } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePageTitle } from '../composables/usePageTitle'
import { usePermission } from '../composables/usePermission'
import type { TenantPayConfigDTO } from '../types/desktop'

defineProps<{ permissions: string[]; storeName?: string }>()

usePageTitle(computed(() => '支付配置'))

const { can } = usePermission()
const canManage = computed(() => can('payment.config.manage'))

const config = ref<TenantPayConfigDTO | null>(null)
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const form = reactive({
  mode: 'direct',
  wxAppid: '',
  wxMchid: '',
  wxSubMchid: '',
  certSerialNo: '',
  apiV3Key: '',
  apiV2Key: '',
  privateKeyPath: '',
  wxPayPublicKeyId: '',
  wxPayPublicKeyPath: '',
  notifyBaseUrl: '',
  enabled: false,
})

const modeOptions = [
  { value: 'direct', label: '直连商户（自有商户号收款）' },
  { value: 'service_provider', label: '服务商（特约商户）' },
]

/** 完整的支付回调地址预览（由回调域名与租户拼接，后端下单时自动生成）。 */
const notifyURLPreview = computed(() => {
  const base = form.notifyBaseUrl.trim().replace(/\/+$/, '')
  if (!base || !config.value?.tenantId) return ''
  return `${base}/nova/pos/v1/pay/wechat/notify/${config.value.tenantId}`
})

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}

/** 用接口返回的配置回填表单（APIv3 密钥不回显，输入框保持为空）。 */
function fillForm(value: TenantPayConfigDTO) {
  config.value = value
  form.mode = value.mode || 'direct'
  form.wxAppid = value.wxAppid || ''
  form.wxMchid = value.wxMchid || ''
  form.wxSubMchid = value.wxSubMchid || ''
  form.certSerialNo = value.certSerialNo || ''
  form.apiV3Key = ''
  form.apiV2Key = ''
  form.privateKeyPath = value.privateKeyPath || ''
  form.wxPayPublicKeyId = value.wxPayPublicKeyId || ''
  form.wxPayPublicKeyPath = value.wxPayPublicKeyPath || ''
  form.notifyBaseUrl = value.notifyBaseUrl || ''
  form.enabled = value.status === 'enabled'
}

/** 加载当前租户的支付配置。 */
async function load() {
  loading.value = true
  error.value = ''
  try {
    fillForm(await desktop.getWechatPayConfig())
  } catch (value) {
    error.value = messageOf(value)
  } finally {
    loading.value = false
  }
}

/** 保存支付配置；APIv3 密钥留空表示保留已保存的密钥。 */
async function save() {
  if (saving.value) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const saved = await desktop.saveWechatPayConfig({
      mode: form.mode,
      wxAppid: form.wxAppid.trim(),
      wxMchid: form.wxMchid.trim(),
      wxSubMchid: form.wxSubMchid.trim(),
      certSerialNo: form.certSerialNo.trim(),
      apiV3Key: form.apiV3Key.trim(),
      apiV2Key: form.apiV2Key.trim(),
      privateKeyPath: form.privateKeyPath.trim(),
      wxPayPublicKeyId: form.wxPayPublicKeyId.trim(),
      wxPayPublicKeyPath: form.wxPayPublicKeyPath.trim(),
      notifyBaseUrl: form.notifyBaseUrl.trim(),
      status: form.enabled ? 'enabled' : 'disabled',
    })
    fillForm(saved)
    notice.value = saved.status === 'enabled' ? '支付配置已保存并启用。' : '支付配置已保存（当前停用）。'
  } catch (value) {
    error.value = messageOf(value)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="flex min-h-0 flex-col gap-4 p-5">
    <Alert v-if="error" variant="destructive">
      <AlertTriangle class="h-4 w-4" />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>
    <Alert v-if="notice">
      <AlertDescription>{{ notice }}</AlertDescription>
    </Alert>
    <Alert v-if="config && !config.configured">
      <AlertTriangle class="h-4 w-4" />
      <AlertDescription>尚未配置微信支付：填写商户参数并保存后即可启用，顾客扫码点餐时才能在线付款。</AlertDescription>
    </Alert>

    <section class="rounded-ds-lg border border-border bg-surface shadow-card">
      <header class="flex items-center justify-between border-b border-border px-4 py-3">
        <h2 class="m-0 flex items-center gap-2 text-sm font-semibold text-fg"><Wallet :size="16" class="text-primary" />微信支付配置</h2>
        <DsButton v-if="canManage" class="h-8 px-3 text-xs" :disabled="saving || loading" @click="save">
          <LoaderCircle v-if="saving" :size="14" class="animate-spin motion-reduce:animate-none" />保存配置
        </DsButton>
      </header>

      <div class="grid gap-4 px-4 py-4 sm:grid-cols-2">
        <div class="grid gap-1.5">
          <Label for="pay-mode">商户模式</Label>
          <Select v-model="form.mode" :disabled="!canManage">
            <SelectTrigger id="pay-mode" class="border-solid"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="option in modeOptions" :key="option.value" :value="option.value">{{ option.label }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-appid">小程序 AppID</Label>
          <Input id="pay-appid" v-model="form.wxAppid" :disabled="!canManage" placeholder="如 wx68d57cf5833222b9" />
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-mchid">微信支付商户号</Label>
          <Input id="pay-mchid" v-model="form.wxMchid" :disabled="!canManage" placeholder="商户平台的商户号（MchID）" />
        </div>
        <div v-if="form.mode === 'service_provider'" class="grid gap-1.5">
          <Label for="pay-sub-mchid">特约商户号</Label>
          <Input id="pay-sub-mchid" v-model="form.wxSubMchid" :disabled="!canManage" placeholder="服务商模式下的特约商户号" />
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-cert-serial">商户证书序列号</Label>
          <Input id="pay-cert-serial" v-model="form.certSerialNo" :disabled="!canManage" placeholder="商户 API 证书序列号" />
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-apiv3">APIv3 密钥</Label>
          <Input id="pay-apiv3" v-model="form.apiV3Key" type="password" :disabled="!canManage" :placeholder="config?.apiV3KeySet ? '已设置，留空表示不修改' : '尚未设置，请输入 32 位 APIv3 密钥'" />
          <p class="m-0 text-xs text-fg-muted">密钥加密保存、不会回显；只有填写时才更新。</p>
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-apiv2">APIv2 密钥（付款码收款用）</Label>
          <Input id="pay-apiv2" v-model="form.apiV2Key" type="password" :disabled="!canManage" :placeholder="config?.apiV2KeySet ? '已设置，留空表示不修改' : '尚未设置，请输入 32 位 APIv2 密钥'" />
          <p class="m-0 text-xs text-fg-muted">快速收银扫顾客付款码走微信 v2 接口，用这把密钥签名；需先在商户平台「API 安全」里设置 APIv2 密钥，再把同一个值填到这里。与 APIv3 密钥是两把，不要混填。</p>
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-private-key">商户私钥文件路径</Label>
          <Input id="pay-private-key" v-model="form.privateKeyPath" :disabled="!canManage" placeholder="如 /opt/nova-pos/certs/apiclient_key.pem" />
          <p class="m-0 text-xs text-fg-muted">私钥文件（apiclient_key.pem）需放在后端服务器上，并保证服务进程可读。</p>
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-pubkey-id">微信支付公钥ID</Label>
          <Input id="pay-pubkey-id" v-model="form.wxPayPublicKeyId" :disabled="!canManage" placeholder="如 PUB_KEY_ID_0111208877112026120700382216001207" />
          <p class="m-0 text-xs text-fg-muted">商户平台 → API 安全 → 微信支付公钥。与公钥文件路径成对填写：填了走公钥验签，都留空走平台证书模式（新商户无平台证书，必须填）。</p>
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-pubkey-path">微信支付公钥文件路径</Label>
          <Input id="pay-pubkey-path" v-model="form.wxPayPublicKeyPath" :disabled="!canManage" placeholder="如 /opt/nova-pos/certs/wechatpay_pubkey.pem" />
          <p class="m-0 text-xs text-fg-muted">在商户平台「微信支付公钥」处下载公钥文件，放到后端服务器上后填它的路径。</p>
        </div>
        <div class="grid gap-1.5">
          <Label for="pay-notify">支付回调域名</Label>
          <Input id="pay-notify" v-model="form.notifyBaseUrl" :disabled="!canManage" placeholder="如 https://tower.usove.online" />
          <p v-if="notifyURLPreview" class="m-0 break-all text-xs text-fg-muted">完整回调地址：{{ notifyURLPreview }}</p>
        </div>
      </div>

      <div class="border-t border-border px-4 py-4">
        <label class="flex items-start gap-3 rounded-ds-md border border-border px-3 py-3">
          <Checkbox :checked="form.enabled" :disabled="!canManage" class="mt-0.5" @update:checked="(value) => { form.enabled = Boolean(value) }" />
          <span>
            <span class="block text-sm font-medium text-fg">启用微信支付</span>
            <span class="mt-0.5 block text-xs text-fg-muted">启用前需补齐 AppID、商户号、证书序列号、私钥路径、回调域名与 APIv3 密钥，缺项时保存会被拒绝并提示。</span>
          </span>
        </label>
      </div>
    </section>
  </div>
</template>
