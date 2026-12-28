<script setup>
defineProps({
  crumb: { type: String, required: true },
  tag: { type: String, required: true }
})
</script>

<template>
  <section class="page-hero wrap">
    <div class="crumb">
      <NuxtLink to="/">首页</NuxtLink>
      <span class="sep">/</span>
      <span>{{ crumb }}</span>
    </div>
    <span class="tag">{{ tag }}</span>
    <h1><slot /></h1>
    <p><slot name="sub" /></p>
    <slot name="below" />
  </section>
</template>
