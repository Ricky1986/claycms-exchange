<script setup>
definePageMeta({ title: '服务条款' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：本页面为设计原型。上文法律文本仅为示意性占位内容，不构成法律建议。">
    <PageHero crumb="期限" tag="法律">
      服务条款
      <template #sub>最后更新：2026 年 8 月 1 日</template>
    </PageHero>

    <section class="wrap">
      <div class="content-card">
        <div class="prose">
          <p class="lede">本服务条款（"条款"）约束你对 ClayCMS 交易所平台的访问与使用。创建账户或使用我们的服务，即表示你同意受本条款约束。</p>

          <h2>1. 条款的接受</h2>
          <p>访问 ClayCMS 交易所，即表示你确认你已年满 18 周岁，并具备签订本条款的法律能力。若你不同意本条款的任何部分，则不得使用本平台。</p>

          <h2>2. 适用资格</h2>
          <p>若你位于我们的服务受适用法律禁止的司法辖区，或是该辖区的公民或居民，则不得使用本平台。你有责任遵守所在司法辖区的法律。</p>

          <h2>3. 账户注册</h2>
          <ul>
            <li>你必须在注册与验证期间提供准确、完整的信息。</li>
            <li>你须自行负责妥善保管你的凭证。</li>
            <li>一旦发现任何未经授权访问你账户的情况，你必须立即通知我们。</li>
          </ul>

          <h2>4. 交易与下单</h2>
          <p>订单将依据市场状况、流动性与适用限制尽最大努力撮合成交。若涉嫌市场操纵、系统错误或监管要求，我们保留取消或限制订单的权利。</p>

          <h2>5. 费率</h2>
          <p>适用费率公布于我们的 <NuxtLink to="/fees">费率页面</NuxtLink>，并可能不时更新。下单即表示你同意支付成交时生效的费率。</p>

          <h2>6. 禁止行为</h2>
          <ul>
            <li>市场操纵、对倒交易或幌骗。</li>
            <li>将平台用于非法活动。</li>
            <li>试图未经授权访问系统或其他用户的账户。</li>
            <li>违反任何制裁或反洗钱法律。</li>
          </ul>

          <h2>7. 风险提示</h2>
          <p>交易数字资产涉及重大风险。你确认已了解这些风险，并自行对交易决策负责。请仔细阅读我们的 <NuxtLink to="/risk">风险提示</NuxtLink>。</p>

          <h2>8. 责任限制</h2>
          <p>在法律允许的最大范围内，除重大过失或故意不当行为外，ClayCMS 交易所不对因你使用平台而产生的间接、附带或后果性损害承担责任。</p>

          <h2>9. 终止</h2>
          <p>若你违反本条款、违反监管要求，或法律另有允许，我们可随时暂停或终止你对平台的访问。</p>

          <h2>10. 条款变更</h2>
          <p>我们可能不时更新本条款。重大变更将通过平台或电子邮件通知。变更生效后继续使用平台，即视为接受修订后的条款。</p>

          <h2>11. 联系方式</h2>
          <p>有关本条款的问题可发送至 <a href="#">legal@claycms.exchange</a>。</p>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
