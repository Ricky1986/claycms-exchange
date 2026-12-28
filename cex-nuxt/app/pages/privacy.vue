<script setup>
definePageMeta({ title: '隐私政策' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：本页面为设计原型。上文隐私文本仅为示意性占位内容，不构成法律建议。">
    <PageHero crumb="隐私政策" tag="法律">
      隐私政策
      <template #sub>最后更新：2026 年 8 月 1 日</template>
    </PageHero>

    <section class="wrap">
      <div class="content-card">
        <div class="prose">
          <p class="lede">我们重视你的隐私。本政策说明我们收集哪些数据、如何使用这些数据，以及你所拥有的选择。</p>

          <h2>1. 我们收集的信息</h2>
          <ul>
            <li><strong>账户数据:</strong> 姓名、邮箱及用于验证的身份证明文件。</li>
            <li><strong>交易数据:</strong> 充值、提现与交易行为。</li>
            <li><strong>设备数据:</strong> IP 地址、浏览器类型与设备标识符。</li>
            <li><strong>使用数据:</strong> 访问的页面、使用的功能与偏好设置。</li>
          </ul>

          <h2>2. 我们如何使用你的信息</h2>
          <ul>
            <li>用于提供、运营和改进我们的服务。</li>
            <li>用于履行法律与监管义务，包括 KYC/AML。</li>
            <li>用于检测并防范欺诈、滥用与安全威胁。</li>
            <li>用于就你的账户与服务更新与你沟通。</li>
          </ul>

          <h2>3. 我们如何共享信息</h2>
          <p>我们不会出售你的个人数据。在法律要求的情况下，我们可能向服务提供商、监管机构与执法机关共享信息；在适用时亦会在征得你同意后共享。</p>

          <h2>4. 数据安全</h2>
          <p>我们使用加密、访问控制与持续监控来保护你的数据。但互联网上的任何传输方式都无法做到绝对安全。</p>

          <h2>5. 数据保留</h2>
          <p>我们会在提供服务与履行法律义务所需的期限内保留个人数据，之后将安全删除或匿名化。</p>

          <h2>6. 你的权利</h2>
          <p>视你的司法辖区而定，你可能有权访问、更正、删除或导出你的个人数据，并有权反对或限制某些处理行为。请联系我们以行使这些权利。</p>

          <h2>7. Cookie</h2>
          <p>我们使用 Cookie 及类似技术来记住偏好、保障会话安全并了解使用情况。你可以通过浏览器设置管理 Cookie。</p>

          <h2>8. 联系方式</h2>
          <p>如需隐私相关请求，请联系我们的数据保护官 <a href="#">privacy@claycms.exchange</a>。</p>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
