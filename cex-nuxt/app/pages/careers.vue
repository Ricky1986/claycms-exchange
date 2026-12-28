<script setup>
definePageMeta({ title: '招聘' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'

const jobs = [
  { title: '高级后端工程师 — 撮合引擎', dept: '工程', loc: '远程 · 欧洲/中东/非洲', type: '全职', hot: true },
  { title: '资深安全工程师 — 资产托管', dept: '安全', loc: '远程 · 全球', type: '全职', hot: false },
  { title: '产品设计师 — 交易体验', dept: '设计', loc: '远程 · 美洲', type: '全职', hot: false },
  { title: '合规分析师 — AML/KYC', dept: '法务与合规', loc: '新加坡 · 混合办公', type: '全职', hot: false },
  { title: '开发者布道师 — API 与文档', dept: '开发者关系', loc: '远程 · 全球', type: '全职', hot: false },
  { title: '数据科学家 — 市场风险', dept: '数据', loc: '远程 · 欧洲/中东/非洲', type: '全职', hot: false }
]
</script>

<template>
  <DefaultLayout risk="风险提示：交易数字资产涉及重大风险。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="招聘" tag="招聘">
      成就<span class="grad">你职业生涯的巅峰</span>
      <template #sub>加入 800 多位塑造金融未来的建设者。远程优先、全球化、使命驱动。</template>
    </PageHero>

    <section class="wrap">
      <div class="g3">
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2 2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5M2 12l10 5 10-5"/></svg></div><h3>远程优先</h3><p>随时随地办公，弹性作息，并提供居家办公补贴。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/></svg></div><h3>主人翁与股权</h3><p>可观的股权、有竞争力的薪酬，以及对工作的真正主导权。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09zM12 15l-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z"/></svg></div><h3>快速成长</h3><p>高影响力的难题、导师制，以及面向所有人的学习预算。</p></div>
      </div>
    </section>

    <section class="section wrap">
      <div class="sec-head">
        <span class="tag">开放职位</span>
        <h2>我们正在招聘</h2>
      </div>
      <div style="display:flex;flex-direction:column;gap:12px;max-width:820px;margin:0 auto;">
        <a v-for="j in jobs" :key="j.title" href="#" class="job">
          <div class="info"><h3>{{ j.title }}</h3><div class="meta"><span>{{ j.dept }}</span><span>{{ j.loc }}</span><span>{{ j.type }}</span></div></div>
          <span v-if="j.hot" class="badge accent">热门</span><span class="arrow">→</span>
        </a>
      </div>
    </section>
  </DefaultLayout>
</template>
