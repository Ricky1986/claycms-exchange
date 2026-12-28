<script setup>
definePageMeta({ title: '牌照' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
</script>

<template>
  <DefaultLayout risk="风险提示：本页面为设计原型。上文牌照信息仅为示意性占位内容，不构成法律建议。">
    <PageHero crumb="牌照" tag="法律">
      牌照与注册
      <template #sub>我们的运营范围与所持授权。</template>
    </PageHero>

    <section class="wrap">
      <div class="content-card">
        <div class="prose">
          <p class="lede">ClayCMS 交易所通过当地受监管实体运营，在全球各司法辖区提供合规服务。</p>

          <h2>监管牌照</h2>
          <ul>
            <li><strong>新加坡</strong> — 主要支付机构牌照（新加坡金融管理局）。</li>
            <li><strong>欧盟</strong> — 虚拟资产服务提供商注册（MiCA）。</li>
            <li><strong>英国</strong> — 注册加密资产公司（英国金融行为监管局）。</li>
            <li><strong>阿联酋</strong> — 虚拟资产服务提供商牌照（VARA）。</li>
            <li><strong>美国</strong> — 货币服务业务注册（FinCEN）及州级货币传输牌照。</li>
          </ul>

          <h2>运营实体</h2>
          <ul>
            <li>ClayCMS 交易所 Pte. Ltd. — 新加坡（全球服务）。</li>
            <li>ClayCMS 交易所 (EU) Ltd. — 欧洲经济区。</li>
            <li>ClayCMS 交易所有限公司 — 英国。</li>
          </ul>

          <h2>合规体系</h2>
          <p>我们依照 FATF 指引，维护全面的反洗钱（AML）、反恐怖融资（CTF）与制裁合规体系，包括客户尽职调查、交易监控与可疑活动报告。</p>

          <h2>审计与认证</h2>
          <ul>
            <li>SOC 2 类型 II 认证（每年）。</li>
            <li>独立资产储备证明鉴证（每月）。</li>
            <li>渗透测试与安全评估（每季度）。</li>
          </ul>

          <h2>联系方式</h2>
          <p>如有监管相关咨询，请联系 <a href="#">compliance@claycms.exchange</a>。</p>
        </div>
      </div>
    </section>
  </DefaultLayout>
</template>
