<script setup>
// 圆形币种图标块：仅渲染 <span class="ic">，尺寸由所在上下文（.mtable / .dd-btn / .dd-item）决定。
defineProps({
  char: { type: String, required: true },
  bg: { type: String, required: true }
})
</script>

<template>
  <span class="ic" :style="{ background: bg }">{{ char }}</span>
</template>
