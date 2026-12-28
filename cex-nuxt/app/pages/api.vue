<script setup>
definePageMeta({ title: 'API 文档' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：API 密钥具有真实访问权限——请妥善保管。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="API 文档" tag="开发者">
      使用 <span class="grad">ClayCMS API</span> 构建
      <template #sub>用于行情数据、交易与账户管理的 REST 和 WebSocket API——提供 Python、JS 和 Go 语言库。</template>
      <template #below>
        <div class="hero-cta" style="margin-top:24px;">
          <a class="btn btn-primary" href="#">获取 API 密钥</a>
          <a class="btn btn-ghost" href="#">参考文档（REST）</a>
        </div>
      </template>
    </PageHero>

    <section class="wrap">
      <div class="g3" style="margin-bottom:32px;">
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 3 14h9l-1 8 10-12h-9l1-8z"/></svg></div><h3>REST API</h3><p>用于下单、余额与历史记录的鉴权接口。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"/></svg></div><h3>WebSocket</h3><p>低延迟的实时行情、深度与成交推送。</p></div>
        <div class="feature"><div class="ic"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg></div><h3>SDK</h3><p>适用于 Python、JavaScript 和 Go 的官方库。</p></div>
      </div>

      <div class="content-card" style="padding:32px;">
        <h3 style="font-size:18px;font-weight:700;margin-bottom:16px;">快速开始 — REST</h3>
        <pre class="code"><span class="c"># 获取 BTC/USDT 最新行情</span>
<span class="k">curl</span> -s <span class="s">"https://api.claycms.exchange/v1/ticker?symbol=BTCUSDT"</span> \
  -H <span class="s">"X-API-Key: YOUR_API_KEY"</span></pre>
      </div>

      <div class="content-card" style="padding:32px;margin-top:16px;">
        <h3 style="font-size:18px;font-weight:700;margin-bottom:16px;">快速开始 — WebSocket</h3>
        <pre class="code"><span class="c">// 订阅 BTC/USDT 成交</span>
<span class="k">const</span> ws = <span class="k">new</span> <span class="f">WebSocket</span>(<span class="s">"wss://stream.claycms.exchange/ws"</span>);
ws.onopen = () => ws.send(<span class="f">JSON.stringify</span>({
  <span class="n">method</span>: <span class="s">"subscribe"</span>,
  <span class="n">channel</span>: <span class="s">"trades"</span>,
  <span class="n">symbol</span>: <span class="s">"BTCUSDT"</span>
}));</pre>
      </div>

      <div class="markets" style="margin-top:16px;">
        <div class="markets-head"><h3>核心接口</h3></div>
        <div style="overflow-x:auto;">
          <table class="mtable" style="min-width:640px;">
            <thead><tr><th>方法</th><th>接口</th><th>说明</th></tr></thead>
            <tbody>
              <tr><td><span class="badge up">GET</span></td><td class="mono">/v1/ticker</td><td class="num">最新价格与 24 小时数据</td></tr>
              <tr><td><span class="badge up">GET</span></td><td class="mono">/v1/depth</td><td class="num">订单簿快照</td></tr>
              <tr><td><span class="badge accent">POST</span></td><td class="mono">/v1/order</td><td class="num">提交新订单</td></tr>
              <tr><td><span class="badge warn">DELETE</span></td><td class="mono">/v1/order</td><td class="num">撤消挂单</td></tr>
              <tr><td><span class="badge up">GET</span></td><td class="mono">/v1/account</td><td class="num">余额与持仓</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
