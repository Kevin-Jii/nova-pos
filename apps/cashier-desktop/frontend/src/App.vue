<script setup lang="ts">
const shell = provideAppShell()
const cashier = useCashierStore()
</script>

<template>
  <div class="app-shell ds-root bg-background text-fg font-sans">
    <Loading :active="cashier.loading" />

    <LoginView v-if="shell.showLogin" @completed="shell.onLoginCompleted" />
    <StoreSelectView v-else-if="shell.needsStore" />
    <AdminLayout v-else-if="shell.showAdmin" />
    <CashierWorkspace v-else />

    <div v-if="shell.handoverNotice && cashier.selectedStore && cashier.shift === null" class="fixed bottom-4 left-1/2 z-40 -translate-x-1/2 rounded-ds-md border border-success/20 bg-success-subtle px-4 py-2 text-sm text-success shadow-dropdown">
      {{ shell.handoverNotice }}
    </div>
    <ShiftHandover :open="shell.showHandover" :shift="cashier.shift" @close="shell.showHandover = false" @completed="shell.onHandoverCompleted" />
    <ShiftOpenDialog />
    <SaleResultDialog />
    <CashRefundDialog />
  </div>
</template>
