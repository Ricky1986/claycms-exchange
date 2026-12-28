<script setup>
definePageMeta({ title: '新闻' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'

const releases = [
  { title: 'ClayCMS 交易所全球用户突破 1200 万', date: 'Aug 10, 2026', cat: '公司' },
  { title: 'ClayCMS 上线实时资产储备证明，每日验证', date: 'Jul 30, 2026', cat: '产品' },
  { title: 'ClayCMS 在新加坡获得主要支付机构牌照', date: 'Jul 21, 2026', cat: '监管' },
  { title: 'ClayCMS 合约产品扩展至 125 倍杠杆', date: 'Jul 8, 2026', cat: '产品' },
  { title: 'ClayCMS 任命新任首席安全官', date: 'Jun 18, 2026', cat: '公司' }
]
</script>

<template>
  <DefaultLayout risk="风险提示：新闻材料仅供参考。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="新闻" tag="新闻">
      新闻中心<span class="grad">与媒体资源</span>
      <template #sub>面向记者提供的最新公告、品牌素材与媒体联络方式。</template>
    </PageHero>

    <section class="wrap">
      <div class="g2" style="margin-bottom:24px;">
        <a href="#" class="content-card" style="padding:28px;text-align:left;display:block;">
          <span class="badge accent" style="margin-bottom:14px;">媒体资料包</span>
          <h3 style="font-size:18px;font-weight:700;margin-bottom:8px;">下载品牌素材</h3>
          <p style="color:var(--muted);font-size:14px;">SVG 与 PNG 格式的标识、文字标、配色方案与使用规范。</p>
        </a>
        <a href="#" class="content-card" style="padding:28px;text-align:left;display:block;">
          <span class="badge neutral" style="margin-bottom:14px;">联系方式</span>
          <h3 style="font-size:18px;font-weight:700;margin-bottom:8px;">媒体咨询</h3>
          <p style="color:var(--muted);font-size:14px;">如需采访，请联系我们的传播团队 press@claycms.exchange。</p>
        </a>
      </div>

      <div style="display:flex;flex-direction:column;gap:12px;max-width:820px;margin:0 auto;">
        <a v-for="r in releases" :key="r.title" href="#" class="job">
          <div class="info"><h3>{{ r.title }}</h3><div class="meta"><span>{{ r.date }}</span><span>{{ r.cat }}</span></div></div><span class="arrow">→</span>
        </a>
      </div>
    </section>
  </DefaultLayout>
</template>
