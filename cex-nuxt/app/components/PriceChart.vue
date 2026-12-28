<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePriceChart } from '../composables/usePriceChart.js'

const { t } = useI18n()
const chartEl = ref(null)
const {
  current, rangeIndex, loading, error, hasData, meta, ranges, footDefault, setRange
} = usePriceChart({ chartEl })
</script>

<template>
  <section class="price-card">
    <div class="pc-head">
      <div class="pc-title">
        <span class="ic" :style="{ background: meta.bg }">{{ meta.c }}</span>
        <span class="sym mono">{{ current }}/CNY</span>
        <span class="lbl">{{ t(current === 'USDT' ? 'buy.chart.rateTrend' : 'buy.chart.priceTrend') }}</span>
      </div>
      <div class="pc-ranges">
        <button
          v-for="(r, i) in ranges"
          :key="r.key"
          type="button"
          class="pc-range"
          :class="{ on: i === rangeIndex }"
          @click="setRange(i)"
        >{{ t(r.labelKey) }}</button>
      </div>
    </div>

    <div class="pc-body">
      <div class="pc-chart" ref="chartEl"></div>
      <div v-if="loading" class="pc-mask"><span class="spin"></span><span class="lbl">{{ t('buy.chart.loading') }}</span></div>
      <div v-else-if="!hasData && error" class="pc-mask"><span class="empty">{{ t(error) }}</span></div>
    </div>

    <div class="pc-foot mono"><bdi>{{ footDefault }}</bdi></div>
  </section>
</template>
