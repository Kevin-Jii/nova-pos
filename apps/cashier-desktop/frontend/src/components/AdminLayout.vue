<script setup lang="ts">
import { LogOut, Wifi } from '@lucide/vue'
import { DsButton } from '@/design-system/components'
import { useRouteTransition } from '@/composables/useRouteTransition'

const shell = useAppShell()
const cashier = useCashierStore()
const { hooks: routeTransitionHooks } = useRouteTransition()
</script>

<template>
  <section class="flex h-full min-h-0 overflow-hidden">
    <aside class="flex w-[220px] shrink-0 flex-col border-r border-border bg-surface">
      <button v-if="!shell.isPlatform" type="button" class="flex items-center gap-2.5 border-0 bg-transparent px-5 py-5 text-left text-fg" @click="shell.navigate('pos')">
        <AppLogo :size="21"/>
        <strong class="text-sm font-semibold">Nova POS</strong>
      </button>
      <div v-else class="flex items-center gap-2.5 px-5 py-5 text-fg">
        <AppLogo :size="21"/>
        <strong class="text-sm font-semibold">Nova POS</strong>
      </div>
      <nav class="flex flex-1 flex-col gap-0.5 px-3">
        <AppNavItems :items="shell.menus" :active-view="shell.activeView" variant="sidebar" @navigate="shell.navigate" />
      </nav>
      <div class="mt-auto flex items-center gap-2.5 border-t border-border px-4 py-4">
        <span class="grid h-9 w-9 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-xs font-bold text-primary">{{ shell.initials(cashier.session?.user.displayName) }}</span>
        <div class="min-w-0 flex-1">
          <strong class="block truncate text-xs text-fg">{{ cashier.session?.user.displayName || cashier.session?.user.username }}</strong>
          <small class="truncate text-[10px] text-fg-muted">{{ shell.accountContextLabel }}</small>
        </div>
        <DsButton variant="ghost" class="h-8 w-8 shrink-0 p-0" title="退出登录" @click="cashier.logout"><LogOut :size="16"/></DsButton>
      </div>
    </aside>
    <main class="flex min-h-0 min-w-0 flex-1 flex-col bg-background">
      <header class="flex h-[70px] shrink-0 items-center justify-between gap-4 border-b border-border bg-surface px-6">
        <h1 class="m-0 min-w-0 truncate text-xl font-semibold tracking-tight text-fg">{{ shell.pageTitle }}</h1>
        <div class="flex items-center gap-3">
          <div v-if="shell.isPlatform && shell.activeView !== 'restaurants' && shell.activeView !== 'menus'" class="flex items-center gap-2">
            <Label class="text-xs text-fg-muted">管理租户</Label>
            <Select :model-value="cashier.selectedTenant?.id || undefined" :disabled="cashier.loading" @update:model-value="(v) => shell.changeTenant(String(v ?? ''))">
              <SelectTrigger class="h-9 w-[220px]">
                <SelectValue placeholder="请选择租户" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="tenant in cashier.tenants" :key="tenant.id" :value="tenant.id">
                  {{ tenant.name }} · {{ tenant.code }}{{ tenant.status!==1 ? ' · 已停用' : '' }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <Badge variant="secondary" class="gap-1.5 bg-success-subtle text-success"><Wifi :size="14"/>云端在线</Badge>
        </div>
      </header>
      <div class="relative min-h-0 flex-1 overflow-hidden">
        <Transition mode="out-in" v-bind="routeTransitionHooks">
          <div :key="shell.activeView" class="h-full min-h-0 w-full overflow-auto">
            <AdminRestaurants v-if="shell.activeView==='restaurants' && shell.isPlatform" @tenants-changed="shell.onTenantsChanged" @session-invalidated="shell.handleSessionInvalidated"/>
            <AdminUsers v-else-if="shell.activeView==='users'" :permissions="cashier.permissions" :current-user-id="cashier.session!.user.id" :tenant-ready="shell.tenantReady" :tenant-disabled="shell.tenantDisabled" :tenant-name="shell.tenantLabel" @session-invalidated="shell.handleSessionInvalidated"/>
            <AdminDepartments v-else-if="shell.activeView==='departments'" :tenant-ready="shell.tenantReady" :tenant-disabled="shell.tenantDisabled" :tenant-name="shell.tenantLabel"/>
            <AdminDictionaries v-else-if="shell.activeView==='dictionaries'" :tenant-ready="shell.tenantReady" :tenant-disabled="shell.tenantDisabled" :tenant-name="shell.tenantLabel"/>
            <AdminRoles v-else-if="shell.activeView==='roles'" :permissions="cashier.permissions" :data-scope="cashier.identity?.dataScope || ''" :current-user-id="cashier.session!.user.id" :tenant-ready="shell.tenantReady" :tenant-disabled="shell.tenantDisabled" :tenant-name="shell.tenantLabel" @session-invalidated="shell.handleSessionInvalidated"/>
            <AdminStoreSettings v-else-if="shell.activeView==='settings'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}` : ''" @store-updated="shell.onStoreSettingsChanged" @drawers-changed="shell.onStoreSettingsChanged"/>
            <AdminShifts v-else-if="shell.activeView==='shifts'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" :is-platform="shell.isPlatform" :store-ready="!shell.isPlatform && Boolean(cashier.selectedStore)" :current-shift-id="cashier.shift?.id || ''" @shift-changed="shell.onShiftChanged"/>
            <HistoryOrders v-else-if="shell.activeView==='orders'" :store-name="cashier.selectedStore ? cashier.selectedStore.name : ''" :store-ready="!shell.isPlatform && Boolean(cashier.selectedStore)" :is-platform="shell.isPlatform"/>
            <AdminTables v-else-if="shell.activeView==='tables'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''"/>
            <AdminCatalog v-else-if="shell.activeView==='catalog'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" @catalog-changed="shell.onCatalogChanged"/>
            <AdminPrinters v-else-if="shell.activeView==='printers'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''"/>
            <AdminPayConfig v-else-if="shell.activeView==='pay-config'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''"/>
            <AdminAuditLogs v-else-if="shell.activeView==='audit-logs'" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" :is-platform="shell.isPlatform" :store-ready="!shell.isPlatform && Boolean(cashier.selectedStore)"/>
            <AdminAppReleases v-else-if="shell.activeView==='app-releases' && shell.isPlatform"/>
            <AdminMenus v-else-if="shell.activeView==='menus' && shell.isPlatform" @menus-changed="shell.onMenusChanged"/>
            <div v-else-if="!shell.isKnownView(shell.activeView)" class="flex min-h-[40vh] flex-col items-center justify-center gap-2 p-8 text-center">
              <strong class="text-base text-fg">该功能即将开放</strong>
              <p class="m-0 max-w-md text-sm text-fg-muted">「{{ shell.upcomingMenuName }}」已配置并授权，对应页面还在建设中。不会影响其他已开放的功能。</p>
            </div>
          </div>
        </Transition>
      </div>
    </main>
  </section>
</template>
