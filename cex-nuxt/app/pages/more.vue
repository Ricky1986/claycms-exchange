<script setup>
definePageMeta({ title: '更多功能' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：数字资产价格可能剧烈波动，可能导致本金损失。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="更多功能" tag="产品">
      探索<span class="grad">更多交易方式</span>
      <template #sub>闪兑与法币出入金，满足不同场景下的数字资产需求。</template>
    </PageHero>

    <section class="wrap">
      <div class="g2">
        <NuxtLink class="feature" to="/swap" style="display:block;">
          <div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 16V4M7 4 3 8M7 4l4 4"/><path d="M17 8v12m0 0 4-4m-4 4-4-4"/></svg></div>
          <h3>闪兑</h3>
          <p>无需挂单，按实时报价快速兑换任意两种数字资产。</p>
        </NuxtLink>
        <NuxtLink class="feature" to="/fiat" style="display:block;">
          <div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="6" width="20" height="12" rx="2"/><circle cx="12" cy="12" r="2.5"/><path d="M6 12h.01M18 12h.01"/></svg></div>
          <h3>法币</h3>
          <p>支持多种法币充值提现，银行转账便捷出入金。</p>
        </NuxtLink>
      </div>
    </section>
  </DefaultLayout>
</template>
