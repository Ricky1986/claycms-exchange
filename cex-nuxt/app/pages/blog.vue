<script setup>
definePageMeta({ title: '博客' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'

const posts = [
  { cat: '市场分析', thumb: '📈', title: '比特币突破 6.8 万美元：是什么推动了本轮上涨？', desc: '从 ETF 资金流入、宏观环境与链上信号看突破背后的逻辑。', date: 'Aug 12, 2026', read: '6 分钟阅读' },
  { cat: '安全', thumb: '🛡️', title: '我们的资产储备证明如何运作？一文看懂', desc: '深入解析每日验证 1:1 资产背书的密码学方法。', date: 'Aug 8, 2026', read: '9 分钟阅读' },
  { cat: '教程', thumb: '🎓', title: '合约入门：资金费率与强平', desc: '了解交易永续合约时最关键的两大机制。', date: 'Aug 3, 2026', read: '11 分钟阅读' },
  { cat: '产品', thumb: '🚀', title: '全新行情面板上线', desc: '以更快、更清晰的方式追踪 350+ 交易对的价格、成交与趋势。', date: 'Jul 28, 2026', read: '4 分钟阅读' },
  { cat: '公告', thumb: '⚖️', title: 'ClayCMS 在新加坡获得监管牌照', desc: '这是我们全球合规、可信运营承诺的又一里程碑。', date: 'Jul 21, 2026', read: '3 分钟阅读' },
  { cat: '教程', thumb: '🌱', title: '理财：用加密货币赚取被动收入的指南', desc: '对比质押、储蓄与双币投资，找到适合你的方式。', date: 'Jul 15, 2026', read: '8 分钟阅读' }
]
</script>

<template>
  <DefaultLayout risk="风险提示：内容仅供参考，不构成财务建议。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="博客" tag="博客">
      洞察、研究<span class="grad">与市场动态</span>
      <template #sub>来自 ClayCMS 团队的分析与教程，助你更聪明地交易。</template>
    </PageHero>

    <section class="wrap">
      <div class="filter-bar" style="justify-content:center;">
        <span class="chip on">全部</span><span class="chip">市场分析</span><span class="chip">产品</span><span class="chip">安全</span><span class="chip">教程</span><span class="chip">公告</span>
      </div>

      <div class="g3">
        <a v-for="p in posts" :key="p.title" href="#" class="post-card">
          <div class="thumb">{{ p.thumb }}</div>
          <div class="body">
            <span class="cat">{{ p.cat }}</span>
            <h3>{{ p.title }}</h3>
            <p>{{ p.desc }}</p>
            <div class="meta"><span>{{ p.date }}</span><span>{{ p.read }}</span></div>
          </div>
        </a>
      </div>
    </section>
  </DefaultLayout>
</template>
