<script setup>
// 闪兑币种选择器。抽成组件是因为兑出/兑入两个面板都要一套：
// 下拉、搜索、余额、点外部关闭。
import { ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { assetMeta } from '../data/site.js'

const props = defineProps({
  modelValue: { type: String, required: true },
  options: { type: Array, default: () => [] },   // [{ ccy, min, max }]
  balances: { type: Object, default: () => ({}) }, // ccy -> available
  exclude: { type: String, default: '' },         // 另一个面板已选的币种
  label: { type: String, default: '选择币种' }
})
const emit = defineEmits(['update:modelValue'])

const open = ref(false)
const q = ref('')
const root = ref(null)
const searchRef = ref(null)

const list = computed(() => {
  const kw = q.value.trim().toUpperCase()
  return props.options.filter(o =>
    o.ccy !== props.exclude && (!kw || o.ccy.includes(kw)))
})

function toggle() {
  open.value = !open.value
  if (open.value) {
    q.value = ''
    nextTick(() => { if (searchRef.value) searchRef.value.focus() })
  }
}
function pick(ccy) {
  emit('update:modelValue', ccy)
  open.value = false
  q.value = ''
}
function fmtBal(n) {
  const v = Number(n)
  if (!isFinite(v)) return ''
  return v.toLocaleString('en-US', { maximumFractionDigits: 8 })
}
function onDoc(e) {
  if (root.value && !root.value.contains(e.target)) open.value = false
}

onMounted(() => document.addEventListener('click', onDoc))
onUnmounted(() => document.removeEventListener('click', onDoc))
</script>

<template>
  <div ref="root" class="ccy-pick">
    <button
      type="button"
      class="ccy-btn"
      :class="{ open }"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-label="label"
      @click.stop="toggle"
    >
      <span class="ccy-ic" :style="{ background: assetMeta(modelValue).bg }">{{ assetMeta(modelValue).c }}</span>
      <span class="ccy-sym">{{ modelValue }}</span>
      <span class="chev">▾</span>
    </button>

    <div v-if="open" class="ccy-menu" role="listbox" @click.stop>
      <div class="ccy-search">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="7" /><path d="m21 21-4.3-4.3" />
        </svg>
        <input ref="searchRef" v-model="q" type="text" placeholder="搜索币种" aria-label="搜索币种" />
      </div>
      <div class="ccy-list">
        <button
          v-for="o in list"
          :key="o.ccy"
          type="button"
          class="ccy-item"
          :class="{ on: o.ccy === modelValue }"
          role="option"
          :aria-selected="o.ccy === modelValue"
          @click="pick(o.ccy)"
        >
          <span class="ccy-ic" :style="{ background: assetMeta(o.ccy).bg }">{{ assetMeta(o.ccy).c }}</span>
          <span class="ccy-sym">{{ o.ccy }}</span>
          <span v-if="balances[o.ccy] != null" class="ccy-bal">{{ fmtBal(balances[o.ccy]) }}</span>
        </button>
        <p v-if="!list.length" class="ccy-empty">没有匹配的币种</p>
      </div>
    </div>
  </div>
</template>
