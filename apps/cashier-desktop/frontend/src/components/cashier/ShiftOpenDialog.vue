<script setup lang="ts">
import { AlertTriangle, ChevronLeft, WalletCards } from '@lucide/vue'
import { DsButton } from '@/design-system/components'

const shell = useAppShell()
const cashier = useCashierStore()
</script>

<template>
  <Dialog :open="shell.showShift && Boolean(cashier.selectedStore)" @update:open="(v: boolean) => (shell.showShift = v)">
    <DialogContent class="sm:max-w-md">
      <form class="grid gap-4" @submit.prevent="shell.submitShift">
        <DialogHeader>
          <div class="mb-1 flex h-11 w-11 items-center justify-center rounded-ds-md bg-primary-subtle text-primary">
            <WalletCards :size="22" />
          </div>
          <DialogTitle>开班准备</DialogTitle>
          <DialogDescription>选择钱箱并确认备用金后才能完成收款。</DialogDescription>
        </DialogHeader>
        <div class="grid gap-2">
          <Label>钱箱</Label>
          <Select v-model="shell.drawerId">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="请选择钱箱" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="drawer in cashier.activeDrawers" :key="drawer.id" :value="drawer.id">{{ drawer.name }} · {{ drawer.code }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2">
          <Label for="opening-float">备用金（元）</Label>
          <Input id="opening-float" v-model="shell.openingFloat" inputmode="decimal" required placeholder="0.00" />
        </div>
        <div class="grid gap-2">
          <Label for="shift-note">开班备注</Label>
          <Input id="shift-note" v-model="shell.shiftNote" maxlength="200" placeholder="可选" />
        </div>
        <Alert v-if="!cashier.canOpenShift" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>当前账号不能开班。</AlertDescription>
        </Alert>
        <Alert v-else-if="!cashier.activeDrawers.length" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>门店没有可用的钱箱，无法开班。</AlertDescription>
        </Alert>
        <DialogFooter>
          <DsButton type="button" variant="secondary" @click="shell.backToStores"><ChevronLeft :size="16" />返回选店</DsButton>
          <DsButton type="submit" :disabled="!cashier.canOpenShift || !shell.drawerId || parseYuan(shell.openingFloat) === null || cashier.loading">确认开班</DsButton>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
