<script setup>
definePageMeta({ title: '行情' })
import DefaultLayout from '../components/DefaultLayout.vue'
import PageHero from '../components/PageHero.vue'
import TickerTape from '../components/TickerTape.vue'
import CoinIcon from '../components/CoinIcon.vue'
import { MARKET_META, baseOf } from '../data/site.js'
import { useMarketQuotes } from '../composables/useMarketQuotes.js'
import { decimals, fmtPrice, fmtUsd } from '../lib/format.js'

const { quotes, sparks, filterQ, status, tapeSymbols, filteredSymbols, noResult } = useMarketQuotes()

function metaOf(sym) { return MARKET_META[sym] || { c: baseOf(sym)[0], bg: '#023543' } }
function linkOf(sym) { return { path: '/trade', query: { symbol: baseOf(sym).toLowerCase() } } }
function d(sym) { return quotes[sym] }
function priceOf(sym) { const x = d(sym); return x ? fmtPrice(x.price, decimals(x.price)) : '—' }
function hiOf(sym) { const x = d(sym); return x ? fmtPrice(x.high, decimals(x.price)) : '—' }
function loOf(sym) { const x = d(sym); return x ? fmtPrice(x.low, decimals(x.price)) : '—' }
function volOf(sym) { const x = d(sym); return x ? fmtUsd(x.quoteVolume) : '—' }
function chgCls(sym) { const x = d(sym); if (!x) return ''; return x.chgPct > 0 ? 'up' : x.chgPct < 0 ? 'down' : '' }
function chgText(sym) { const x = d(sym); if (!x) return '—'; return (x.chgPct > 0 ? '+' : '') + x.chgPct.toFixed(2) + '%' }
</script>

<template>
  <DefaultLayout>
    <TickerTape :symbols="tapeSymbols" :quotes="quotes" />

    <PageHero crumb="行情" tag="行情">
      探索 <span class="grad">350+ 个市场</span>
      <template #sub>全部现货交易对的实时价格、成交与趋势。行情通过币安 WebSocket 实时推送。</template>
    </PageHero>

    <section class="wrap">
      <div class="g4" style="margin-bottom:24px;">
        <div class="tile"><div class="lbl">全球总市值</div><div class="val">$2.48T</div><div class="sub up">▲ 1.9%（24小时）</div></div>
        <div class="tile"><div class="lbl">24小时交易量</div><div class="val">$52.4B</div><div class="sub up">▲ 8.2%</div></div>
        <div class="tile"><div class="lbl">BTC 占比</div><div class="val">52.4%</div><div class="sub down">▼ 0.3%</div></div>
        <div class="tile"><div class="lbl">ETH 占比</div><div class="val">17.1%</div><div class="sub up">▲ 0.1%</div></div>
      </div>

      <div class="filter-bar">
        <div class="search">
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/></svg>
          <input v-model="filterQ" type="text" placeholder="搜索币种或交易对…" />
        </div>
      </div>

      <div class="markets">
        <div class="markets-head">
          <h3>现货市场</h3>
          <NuxtLink to="/coins">一键买币 →</NuxtLink>
        </div>
        <div class="mkt-status" :class="{ err: status.err }">
          <span class="dot"></span><span>{{ status.text }}</span><span class="ts">{{ status.ts }}</span>
        </div>
        <table class="mtable">
          <thead>
            <tr><th>交易对</th><th>价格</th><th>24小时涨跌</th><th>24小时最高</th><th>24小时最低</th><th>24小时成交量</th><th>7天趋势</th></tr>
          </thead>
          <tbody>
            <tr v-for="sym in filteredSymbols" :key="sym">
              <td>
                <div class="coin">
                  <NuxtLink class="coin-link" :to="linkOf(sym)" target="_blank" rel="noopener">
                    <CoinIcon :char="metaOf(sym).c" :bg="metaOf(sym).bg" />{{ baseOf(sym) }} <small>/ USDT</small>
                  </NuxtLink>
                </div>
              </td>
              <td class="num">{{ priceOf(sym) }}</td>
              <td class="num" :class="chgCls(sym)">{{ chgText(sym) }}</td>
              <td class="num">{{ hiOf(sym) }}</td>
              <td class="num">{{ loOf(sym) }}</td>
              <td class="num">{{ volOf(sym) }}</td>
              <td class="spark">
                <NuxtLink v-if="sparks[sym]" class="spark-link" :to="linkOf(sym)" target="_blank" rel="noopener">
                  <svg width="90" height="26" viewBox="0 0 90 26"><polyline :points="sparks[sym].points" fill="none" :stroke="sparks[sym].color" stroke-width="2" /></svg>
                </NuxtLink>
                <span v-else style="color:var(--muted-2);font-family:var(--mono);">…</span>
              </td>
            </tr>
            <tr v-if="noResult">
              <td colspan="7" style="color:var(--muted-2);text-align:center;padding:26px 0;">未找到匹配的交易对</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </DefaultLayout>
</template>
