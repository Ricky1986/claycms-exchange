<script setup>
definePageMeta({ title: '关于' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：交易数字资产涉及重大风险。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="关于" tag="关于我们">
      打造<span class="grad">下一个时代应有的</span>交易所
      <template #sub>ClayCMS 交易所致力于让数字资产对每个人都安全、快速、触手可及——从首次购买的散户到机构用户。</template>
    </PageHero>

    <section class="wrap">
      <div class="content-card" style="text-align:center;">
        <div class="prose" style="max-width:720px;">
          <p class="lede">我们始于一个朴素的信念：交易加密货币不应以牺牲安全、速度或公平为代价。</p>
          <p>我们将高性能撮合引擎与机构级托管相结合，并对两者始终如一地保持透明。</p>
          <p>我们的团队汇聚了来自全球顶尖交易所、金融科技与基础设施公司的工程师、安全研究员和运营专家。我们因一个共同使命而凝聚：为每个人带来开放、易用的金融基础设施。</p>
        </div>
      </div>
    </section>

    <section class="section wrap">
      <div class="sec-head">
        <span class="tag">我们的价值观</span>
        <h2>我们的立场</h2>
      </div>
      <div class="g4">
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg></div><h3>安全第一</h3><p>我们像守护自己的资产一样守护用户资产——因为它们本就是。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 3 14h9l-1 8 10-12h-9l1-8z"/></svg></div><h3>极致速度</h3><p>亚毫秒级成交，因为每一毫秒都至关重要。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/></svg></div><h3>透明</h3><p>公开的费率、公开的储备金，以及坦诚的沟通。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg></div><h3>用户至上</h3><p>每一项决策都始于信任我们的人。</p></div>
      </div>
    </section>

  </DefaultLayout>
</template>
