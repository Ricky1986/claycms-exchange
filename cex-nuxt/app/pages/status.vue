<script setup>
definePageMeta({ title: '系统状态' })
import DefaultLayout from '../components/DefaultLayout.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：状态数据仅为示意。本页面为设计原型——不包含任何实际功能。">
    <section class="page-hero wrap">
      <div class="crumb"><NuxtLink to="/">首页</NuxtLink><span class="sep">/</span><span>状态</span></div>
      <span class="tag">系统状态</span>
      <div class="status-hero"><span class="dot"></span><h1>所有系统<span class="grad">运行正常</span></h1></div>
      <p>最近检查于 14:32 UTC · 过去 90 天可用性 99.99%。</p>
    </section>

    <section class="wrap" style="max-width:820px;">
      <div class="content-card" style="padding:28px;">
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:14px;">
          <span style="font-weight:700;">可用性 — 过去 90 天</span>
          <span class="mono" style="color:var(--muted);font-size:13px;">99.99%</span>
        </div>
        <div class="uptime">
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="minor"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
          <i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i><i class="ok"></i>
        </div>
      </div>

      <div style="display:flex;flex-direction:column;gap:12px;margin-top:20px;">
        <div class="incident">
          <span class="status-dot ok"></span>
          <div><h3>现货与合约交易</h3><p>撮合引擎、订单路由与行情数据。</p></div>
          <span class="badge up" style="margin-left:auto;">运行正常</span>
        </div>
        <div class="incident">
          <span class="status-dot ok"></span>
          <div><h3>充值提现</h3><p>所有网络均正常处理。</p></div>
          <span class="badge up" style="margin-left:auto;">运行正常</span>
        </div>
        <div class="incident">
          <span class="status-dot ok"></span>
          <div><h3>网页端与移动端应用</h3><p>各平台均未报告问题。</p></div>
          <span class="badge up" style="margin-left:auto;">运行正常</span>
        </div>
        <div class="incident">
          <span class="status-dot ok"></span>
          <div><h3>API 与 WebSocket</h3><p>REST 与流式接口运行稳定。</p></div>
          <span class="badge up" style="margin-left:auto;">运行正常</span>
        </div>
        <div class="incident">
          <span class="status-dot ok"></span>
          <div><h3>理财与质押</h3><p>奖励按计划结算。</p></div>
          <span class="badge up" style="margin-left:auto;">运行正常</span>
        </div>
      </div>

      <div class="sec-head" style="margin-top:40px;">
        <span class="tag">过往事件</span>
        <h2>事件历史</h2>
      </div>
      <div style="display:flex;flex-direction:column;gap:12px;">
        <div class="incident">
          <span class="status-dot minor"></span>
          <div><h3>API 延迟升高 <span class="date">2026 年 8 月 7 日</span></h3><p>部分用户 WebSocket 重连。14 分钟内已解决。</p></div>
          <span class="badge warn" style="margin-left:auto;">已解决</span>
        </div>
        <div class="incident">
          <span class="status-dot minor"></span>
          <div><h3>ETH 提现延迟 <span class="date">2026 年 7 月 19 日</span></h3><p>节点同步延迟。42 分钟内已解决，无资金受影响。</p></div>
          <span class="badge warn" style="margin-left:auto;">已解决</span>
        </div>
        <div class="incident">
          <span class="status-dot outage"></span>
          <div><h3>移动端应用中断 <span class="date">2026 年 6 月 2 日</span></h3><p>iOS 端登录不可用，持续 1 小时 20 分钟。根因已修复并持续监控。</p></div>
          <span class="badge down" style="margin-left:auto;">已解决</span>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
