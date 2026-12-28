<script setup>
definePageMeta({ title: '费率' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
import { useAuthModal } from '../composables/useAuthModal.js'

const { open } = useAuthModal()
</script>

<template>
  <DefaultLayout risk="风险提示：费率等级仅为示意，可能随时调整。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="费率" tag="定价">
      简单、<span class="grad">透明的费率</span>
      <template #sub>无隐藏成本。持有我们的代币或提升 30 天交易量，即可降低交易费率。</template>
    </PageHero>

    <section class="wrap">
      <div class="markets">
        <div class="markets-head"><h3>现货交易费率</h3></div>
        <div style="overflow-x:auto;">
          <table class="mtable" style="min-width:720px;">
            <thead><tr><th>等级</th><th>30 天交易量（美元）</th><th>挂单费率</th><th>吃单费率</th><th>持币折扣后</th></tr></thead>
            <tbody>
              <tr><td><span class="badge neutral">L0</span></td><td class="num">&lt; $50K</td><td class="num">0.1000%</td><td class="num">0.1000%</td><td class="num">0.0750%</td></tr>
              <tr><td><span class="badge neutral">L1</span></td><td class="num">≥ $50K</td><td class="num">0.0800%</td><td class="num">0.0900%</td><td class="num">0.0600%</td></tr>
              <tr><td><span class="badge neutral">L2</span></td><td class="num">≥ $500K</td><td class="num">0.0600%</td><td class="num">0.0800%</td><td class="num">0.0450%</td></tr>
              <tr><td><span class="badge accent">L3</span></td><td class="num">≥ $5M</td><td class="num">0.0400%</td><td class="num">0.0700%</td><td class="num">0.0300%</td></tr>
              <tr><td><span class="badge accent">L4</span></td><td class="num">≥ $50M</td><td class="num">0.0200%</td><td class="num">0.0500%</td><td class="num">0.0150%</td></tr>
              <tr><td><span class="badge accent">L5</span></td><td class="num">≥ $500M</td><td class="num">0.0000%</td><td class="num">0.0350%</td><td class="num">0.0000%</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="g2" style="margin-top:16px;">
        <div class="markets">
          <div class="markets-head"><h3>合约交易费率</h3></div>
          <table class="mtable">
            <thead><tr><th>等级</th><th>挂单</th><th>吃单</th></tr></thead>
            <tbody>
              <tr><td><span class="badge neutral">L0</span></td><td class="num">0.0200%</td><td class="num">0.0500%</td></tr>
              <tr><td><span class="badge neutral">L2</span></td><td class="num">0.0120%</td><td class="num">0.0400%</td></tr>
              <tr><td><span class="badge accent">L4</span></td><td class="num">0.0040%</td><td class="num">0.0250%</td></tr>
              <tr><td><span class="badge accent">L5</span></td><td class="num">-0.0100%</td><td class="num">0.0180%</td></tr>
            </tbody>
          </table>
        </div>
        <div class="markets">
          <div class="markets-head"><h3>充值与提现</h3></div>
          <table class="mtable">
            <thead><tr><th>方法</th><th>充值</th><th>提现</th></tr></thead>
            <tbody>
              <tr><td>加密货币</td><td class="num up">免费</td><td class="num">网络手续费</td></tr>
              <tr><td>银行转账</td><td class="num up">免费</td><td class="num">$1.00</td></tr>
              <tr><td>银行卡</td><td class="num">1.5%</td><td class="num">—</td></tr>
              <tr><td>即时入金</td><td class="num">0.5%</td><td class="num">—</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="cta" style="margin-top:32px;">
        <h2>从零挂单费率开始</h2>
        <p>达到 L5 等级或持有我们的代币，即可解锁返佣与折扣。</p>
        <div class="hero-cta">
          <button class="btn btn-primary" type="button" @click="open('signup')">创建账户</button>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
