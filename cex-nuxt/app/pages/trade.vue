<script setup>
definePageMeta({ title: '市场' })
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SiteNav from '../components/SiteNav.vue'
import DemoModal from '../components/DemoModal.vue'
import { useTerminal } from '../composables/useTerminal.js'

const route = useRoute()
const router = useRouter()
const chartEl = ref(null)
const depthAskEl = ref(null)
const depthBidEl = ref(null)

// 下单面板是只读演示：买卖按钮不接任何后端，点了只弹一句提示，
// 与订单页点「我已支付」是同一个操作、同一句话。
const DEMO_NOTICE = '本页面是演示环境，不产生真实交易'
const noticeOpen = ref(false)

const {
  state, form, kLegendHtml, chartLoading, symMenuOpen,
  tickerView, askRows, bidRows, tradeRows,
  SYMBOLS, INTERVALS, IV_LABEL,
  setSymbol, changeInterval, setMode, setBookView, setOrderView, setOrderType,
  onInput, onSlider, toggleSymMenu
} = useTerminal({
  chartEl,
  depthAskEl,
  depthBidEl,
  initialSymbol: route.query.symbol
})

function onSelectSymbol(s) {
  setSymbol(s)
  router.replace({ query: { ...route.query, symbol: state.symbol.coin.toLowerCase() } })
}
</script>

<template>
  <SiteNav :sticky="false" />

  <div class="terminal-shell">
    <section id="stats">
      <div id="symBox">
        <button id="symBtn" @click="toggleSymMenu">
          <span id="symName">{{ state.symbol.display }}</span><span class="caret">▾</span>
        </button>
        <div id="symMenu" :class="{ hidden: !symMenuOpen }">
          <div
            v-for="s in SYMBOLS"
            :key="s"
            class="item"
            :class="{ active: s === state.symbol.display }"
            @click="onSelectSymbol(s)"
          >{{ s }}</div>
        </div>
      </div>
      <div id="priceBox"><span id="lastPrice" :class="tickerView.cls">{{ tickerView.last }}</span><span id="priceUnit">{{ state.symbol.base }}</span></div>
      <div class="stat">24h涨跌<b id="chg" :class="tickerView.cls">{{ tickerView.chg }}</b></div>
      <div class="stat">24h最高<b id="high">{{ tickerView.high }}</b></div>
      <div class="stat">24h最低<b id="low">{{ tickerView.low }}</b></div>
      <div class="stat">24h量(币)<b id="vol">{{ tickerView.vol }}</b></div>
    </section>

    <main id="main">
      <section id="chartCol">
        <div id="chartBar">
          <div class="seg" id="modeSeg">
            <button class="seg-btn" :class="{ active: state.mode === 'k' }" @click="setMode('k')">K线图</button>
            <button class="seg-btn" :class="{ active: state.mode === 'depth' }" @click="setMode('depth')">深度图</button>
          </div>
          <div class="seg" id="intvBar" :style="{ visibility: state.mode === 'k' ? 'visible' : 'hidden' }">
            <button
              v-for="iv in INTERVALS"
              :key="iv"
              class="seg-btn"
              :class="{ active: state.interval === iv }"
              @click="changeInterval(iv)"
            >{{ IV_LABEL[iv] }}</button>
          </div>
          <div id="kLegend" v-html="kLegendHtml"></div>
        </div>
        <div id="chartWrap">
          <div id="tvChart" ref="chartEl" :class="{ hidden: state.mode !== 'k' }"></div>
          <div id="depthWrap" :class="{ hidden: state.mode !== 'depth' }">
            <div class="depthBox"><div class="depthTitle">卖盘深度 Ask</div><canvas id="cvAsk" ref="depthAskEl"></canvas></div>
            <div class="depthBox"><div class="depthTitle">买盘深度 Bid</div><canvas id="cvBid" ref="depthBidEl"></canvas></div>
          </div>
          <div id="chartLoading" :class="{ hidden: !chartLoading }">
            <div class="spin"></div>
            <div class="lbl">加载中…</div>
          </div>
        </div>
      </section>

      <aside id="bookCol">
        <div id="bookTabs">
          <span class="tb" :class="{ active: state.bookView === 'all' }" @click="setBookView('all')">全部</span>
          <span class="tb" :class="{ active: state.bookView === 'trades' }" @click="setBookView('trades')">最新成交</span>
        </div>
        <div id="bookBody" v-show="state.bookView === 'all'">
          <div id="bookHeader"><span>价格(USDT)</span><span>数量(币)</span><span>累计(币)</span></div>
          <div id="askWrap">
            <div class="bookBlock" id="askBlock">
              <div v-for="(r, i) in askRows" :key="'a' + i" class="row" :class="r.empty ? 'empty' : r.cls" :title="r.title">
                <div v-if="!r.empty" class="bar" :style="{ width: r.width + '%' }"></div>
                <div class="p">{{ r.empty ? '' : r.price }}</div>
                <div class="a">{{ r.empty ? '' : r.amount }}</div>
                <div class="c">{{ r.empty ? '' : r.cum }}</div>
              </div>
            </div>
          </div>
          <div id="priceDivider"><span id="bookLast" :class="tickerView.cls">{{ tickerView.last }}</span><span id="bookChg" :class="tickerView.cls">{{ tickerView.bookChg }}</span></div>
          <div id="bidWrap">
            <div class="bookBlock" id="bidBlock">
              <div v-for="(r, i) in bidRows" :key="'b' + i" class="row" :class="r.empty ? 'empty' : r.cls" :title="r.title">
                <div v-if="!r.empty" class="bar" :style="{ width: r.width + '%' }"></div>
                <div class="p">{{ r.empty ? '' : r.price }}</div>
                <div class="a">{{ r.empty ? '' : r.amount }}</div>
                <div class="c">{{ r.empty ? '' : r.cum }}</div>
              </div>
            </div>
          </div>
        </div>
        <div id="tradeBody" v-show="state.bookView === 'trades'">
          <div class="colHead"><span>价格(USDT)</span><span>数量(币)</span><span>时间</span></div>
          <div id="tradeList">
            <template v-if="tradeRows.length">
              <div v-for="(t, i) in tradeRows" :key="i" class="trow">
                <span :class="t.cls">{{ t.price }}</span>
                <span>{{ t.amount }}</span>
                <span class="time">{{ t.time }}</span>
              </div>
            </template>
            <div v-else class="trow" style="justify-content:center;color:var(--muted)">暂无数据</div>
          </div>
        </div>
      </aside>

      <aside id="formCol">
        <div id="formTop">
          <span class="formTitle">下单</span>
          <div class="seg" id="typeSeg">
            <button class="seg-btn" :class="{ active: state.orderType === 'limit' }" @click="setOrderType('limit')">限价</button>
            <button class="seg-btn" :class="{ active: state.orderType === 'market' }" @click="setOrderType('market')">市价</button>
          </div>
        </div>
        <div id="twoCol">
          <!-- ================= 买入 ================= -->
          <div class="side" id="buySide">
            <div class="sideHead buy">买入</div>
            <div class="avail">模拟可用(USDT)<input id="simBase" type="number" min="0" :value="form.simBase" @input="onInput('buy', 'simBase', $event)"></div>
            <div class="field" :class="{ hidden: state.orderType !== 'limit' }" id="buyPriceRow"><label>价格</label><input id="buyPrice" type="number" step="any" :value="form.buyPrice" @input="onInput('buy', 'buyPrice', $event)"><span class="unit">USDT</span></div>
            <div class="field" :class="{ hidden: state.orderType !== 'limit' }" id="buyQtyRow"><label>数量</label><input id="buyQty" type="number" step="any" :value="form.buyQty" @input="onInput('buy', 'buyQty', $event)"><span class="unit">{{ state.symbol.coin }}</span></div>
            <div class="field" :class="{ hidden: state.orderType === 'limit' }" id="buyValRow"><label>金额</label><input id="buyVal" type="number" step="any" placeholder="想花多少钱买" :value="form.buyVal" @input="onInput('buy', 'buyVal', $event)"><span class="unit">USDT</span></div>
            <div class="slider">
              <input id="buySlider" type="range" min="0" max="100" step="25" :value="form.buySlider" @input="onSlider('buy', $event)">
              <div class="marks"><span>0</span><span>25%</span><span>50%</span><span>75%</span><span>100%</span></div>
            </div>
            <div class="hint" id="buyHint">{{ form.buyHint }}</div>
            <button class="act buy" id="buyBtn" @click="noticeOpen = true">买入{{ state.symbol.coin }}</button>
          </div>
          <!-- ================= 卖出 ================= -->
          <div class="side" id="sellSide">
            <div class="sideHead sell">卖出</div>
            <div class="avail">模拟可用(币)<input id="simCoin" type="number" min="0" :value="form.simCoin" @input="onInput('sell', 'simCoin', $event)"></div>
            <div class="field" :class="{ hidden: state.orderType !== 'limit' }" id="sellPriceRow"><label>价格</label><input id="sellPrice" type="number" step="any" :value="form.sellPrice" @input="onInput('sell', 'sellPrice', $event)"><span class="unit">USDT</span></div>
            <div class="field" :class="{ hidden: state.orderType !== 'limit' }" id="sellQtyRow"><label>数量</label><input id="sellQty" type="number" step="any" :value="form.sellQty" @input="onInput('sell', 'sellQty', $event)"><span class="unit">{{ state.symbol.coin }}</span></div>
            <div class="field" :class="{ hidden: state.orderType === 'limit' }" id="sellValRow"><label>数量</label><input id="sellVal" type="number" step="any" placeholder="想卖多少币" :value="form.sellVal" @input="onInput('sell', 'sellVal', $event)"><span class="unit">{{ state.symbol.coin }}</span></div>
            <div class="slider">
              <input id="sellSlider" type="range" min="0" max="100" step="25" :value="form.sellSlider" @input="onSlider('sell', $event)">
              <div class="marks"><span>0</span><span>25%</span><span>50%</span><span>75%</span><span>100%</span></div>
            </div>
            <div class="hint" id="sellHint">{{ form.sellHint }}</div>
            <button class="act sell" id="sellBtn" @click="noticeOpen = true">卖出{{ state.symbol.coin }}</button>
          </div>
        </div>
      </aside>
    </main>

    <section id="bottom">
      <div id="orderCol">
        <div class="seg" id="orderTabs">
          <button class="seg-btn" :class="{ active: state.orderView === 'cur' }" @click="setOrderView('cur')">当前委托</button>
          <button class="seg-btn" :class="{ active: state.orderView === 'his' }" @click="setOrderView('his')">历史委托</button>
        </div>
      </div>

    </section>

    <!-- 买卖按钮的演示提示弹窗：与订单页点「我已支付」是同一个组件、同一句话。
         纯提示（没有 confirm），点「确定」由组件自己关窗。 -->
    <DemoModal :open="noticeOpen" :text="DEMO_NOTICE" @close="noticeOpen = false" />
  </div>
</template>
