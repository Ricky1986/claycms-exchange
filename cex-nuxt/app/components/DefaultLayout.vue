<script setup>
import SiteNav from './SiteNav.vue'
import SiteFooter from './SiteFooter.vue'
import { DEFAULT_RISK } from '../data/site.js'

defineProps({
  showNav: { type: Boolean, default: true },
  showFooter: { type: Boolean, default: true },
  risk: { type: String, default: DEFAULT_RISK }
})
</script>

<template>
  <SiteNav v-if="showNav" />
  <slot />
  <SiteFooter v-if="showFooter" :risk="risk" />
</template>
