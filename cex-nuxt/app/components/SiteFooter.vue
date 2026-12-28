<script setup>
import { BRAND, FOOTER_COLS, FOOT_BOTTOM, SOCIALS, DEFAULT_RISK } from '../data/site.js'

defineProps({
  risk: { type: String, default: DEFAULT_RISK }
})
</script>

<template>
  <footer>
    <div class="wrap">
      <div class="foot-grid">
        <div class="foot-brand">
          <NuxtLink class="logo" to="/">{{ BRAND.name }}</NuxtLink>
          <p>{{ BRAND.tagline }}</p>
          <div class="socials">
            <a v-for="s in SOCIALS" :key="s.label" href="#" :aria-label="s.label">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                <path :d="s.d" />
              </svg>
            </a>
          </div>
        </div>
        <div v-for="col in FOOTER_COLS" :key="col.title" class="foot-col">
          <h4>{{ col.title }}</h4>
          <NuxtLink v-for="l in col.links" :key="l.to" :to="l.to">{{ l.label }}</NuxtLink>
        </div>
      </div>
      <div class="foot-bottom">
        <span>{{ FOOT_BOTTOM.copyright }}</span>
        <div class="links">
          <NuxtLink v-for="l in FOOT_BOTTOM.links" :key="l.label" :to="l.to">{{ l.label }}</NuxtLink>
        </div>
      </div>
      <p class="risk">{{ risk }}</p>
    </div>
  </footer>
</template>
