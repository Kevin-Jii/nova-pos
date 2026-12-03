<script setup lang="ts">
import { closeMessage, messageQueue, updateMessageHeight } from './message'
import MessageItem from './MessageItem.vue'
</script>

<template>
  <div
    class="ds-root pointer-events-none fixed inset-x-0 top-0 z-[300] font-sans"
    aria-label="消息提示"
  >
    <MessageItem
      v-for="item in messageQueue"
      :key="item.id"
      :message="item.message"
      :type="item.type"
      :icon-class="item.iconClass"
      :use-html="item.dangerouslyUseHTMLString"
      :custom-class="item.customClass"
      :show-close="item.showClose"
      :center="item.center"
      :top="item.top"
      :visible="item.visible"
      @close="closeMessage(item.id)"
      @update:height="updateMessageHeight(item.id, $event)"
    />
  </div>
</template>
