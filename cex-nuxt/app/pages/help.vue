<script setup>
definePageMeta({ title: '帮助中心' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：交易数字资产涉及重大风险。本页面为设计原型——不包含任何实际功能。">
    <PageHero crumb="帮助中心" tag="支持">
      我们能如何<span class="grad">帮助你？</span>
      <template #sub>快速查找答案，或以 20 多种语言联系我们的 7×24 支持团队。</template>
      <template #below>
        <div class="filter-bar" style="justify-content:center;margin-top:26px;">
          <div class="search" style="max-width:440px;">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/></svg>
            <input type="text" placeholder="搜索帮助…" />
          </div>
        </div>
      </template>
    </PageHero>

    <section class="wrap">
      <div class="g4">
        <a href="#" class="feature" style="text-align:center;"><div class="ic" style="margin:0 auto 14px;"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-9-9c2.5 0 4.7 1 6.4 2.7L21 8"/><path d="M21 3v5h-5"/></svg></div><h3>入门指南</h3><p>账户设置、验证与充值。</p></a>
        <a href="#" class="feature" style="text-align:center;"><div class="ic" style="margin:0 auto 14px;"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="22 12 16 12 14 15 10 9 8 12 2 12"/></svg></div><h3>交易</h3><p>订单、费率与交易终端。</p></a>
        <a href="#" class="feature" style="text-align:center;"><div class="ic" style="margin:0 auto 14px;"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg></div><h3>安全</h3><p>双因素认证、账户保护与最佳实践。</p></a>
        <a href="#" class="feature" style="text-align:center;"><div class="ic" style="margin:0 auto 14px;"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 7-10 6L2 7"/></svg></div><h3>充值提现</h3><p>资金、网络与时间。</p></a>
      </div>
    </section>

    <section class="section wrap">
      <div class="sec-head">
        <span class="tag">常见问题</span>
        <h2>常见问题解答</h2>
      </div>
      <div class="faq">
        <div class="faq-item"><h3>如何验证我的账户？</h3><p>前往 设置 → 身份验证，上传政府签发的身份证件与自拍照，并完成简短问卷。大多数验证可在 5 分钟内通过。</p></div>
        <div class="faq-item"><h3>充值提现需要多久？</h3><p>加密货币充值需要网络确认（通常为 1–15 分钟）。提现每隔几分钟批量处理；法币转账需要 1–3 个工作日。</p></div>
        <div class="faq-item"><h3>如何启用双因素认证？</h3><p>前往 设置 → 安全，选择身份验证器应用或硬件密钥。我们强烈建议所有账户都启用双因素认证。</p></div>
        <div class="faq-item"><h3>交易费率是多少？</h3><p>现货费率 0.10% 起，随 30 天交易量递减。合约挂单费率 0.02% 起。完整费率表请参阅我们的 <NuxtLink to="/fees">费率页面</NuxtLink>。</p></div>
        <div class="faq-item"><h3>失去访问权限时如何找回账户？</h3><p>使用"忘记密码"流程，或凭身份证明联系支持。我们的团队将引导你安全地找回账户。</p></div>
        <div class="faq-item"><h3>ClayCMS 交易所是否在我的国家/地区可用？</h3><p>我们在 140 多个国家/地区运营。少数受限司法辖区因监管原因被排除——详情请参阅我们的 <NuxtLink to="/terms">服务条款</NuxtLink>。</p></div>
      </div>
    </section>

    <section class="wrap">
      <div class="cta">
        <h2>还需要帮助？</h2>
        <p>我们的支持团队 7×24 在线，首次响应中位数不到 60 秒。</p>
        <div class="hero-cta">
          <a class="btn btn-primary" href="#">开始在线聊天</a>
          <NuxtLink class="btn btn-ghost" to="/status">查看系统状态</NuxtLink>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
