<script setup lang="ts">
import { AlertTriangle, ChevronRight, LogOut, Store } from '@lucide/vue'
import { DsButton } from '@/design-system/components'

const shell = useAppShell()
const cashier = useCashierStore()
</script>

<template>
  <section class="flex min-h-full flex-col">
    <header class="flex h-[70px] shrink-0 items-center justify-between gap-4 border-b border-border bg-surface px-6">
      <div class="flex items-center gap-2.5">
        <AppLogo :size="21" />
        <strong class="text-sm font-semibold text-fg">Nova POS</strong>
      </div>
      <nav class="flex min-w-0 flex-nowrap items-center gap-1 overflow-x-auto">
        <AppNavItems :items="shell.toolbarMenus" :active-view="shell.activeView" variant="toolbar" @navigate="shell.navigate" />
      </nav>
      <DsButton variant="ghost" @click="cashier.logout"><LogOut :size="16" />退出</DsButton>
    </header>
    <main class="flex flex-1 items-center justify-center p-8">
      <Card class="w-[min(430px,92%)] rounded-ds-lg border-border shadow-card">
        <CardHeader>
          <div class="mb-2 flex h-12 w-12 items-center justify-center rounded-ds-md bg-primary-subtle text-primary">
            <Store :size="24" />
          </div>
          <CardTitle class="text-xl tracking-tight">选择本次收银门店</CardTitle>
          <CardDescription>登录账号：{{ cashier.session?.user.displayName || cashier.session?.user.username }}</CardDescription>
        </CardHeader>
        <CardContent class="flex flex-col gap-4">
          <div class="grid gap-2">
            <Label>可用门店</Label>
            <Select v-model="shell.selectedStoreId">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="请选择门店" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="store in cashier.stores" :key="store.storeId" :value="store.storeId">{{ store.name }} · {{ store.code }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <p v-if="!cashier.stores.length" class="text-sm text-fg-muted">当前账号没有可用门店。请联系店长或管理员分配门店。</p>
          <Alert v-if="cashier.error" variant="destructive">
            <AlertTriangle :size="16" />
            <AlertDescription>{{ cashier.error }}</AlertDescription>
          </Alert>
          <DsButton class="h-11" :disabled="!shell.selectedStoreId || cashier.loading" @click="shell.submitStore" block>
            {{ shell.activeView === 'tables' ? '进入桌台维护' : shell.activeView === 'catalog' ? '进入商品维护' : '进入门店' }}
            <ChevronRight :size="18" />
          </DsButton>
        </CardContent>
      </Card>
    </main>
  </section>
</template>
