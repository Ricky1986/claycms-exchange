<script setup>
definePageMeta({ title: '订单' })
// 订单列表页（/orders）：两个一级标签 C2C 法币订单 / 现货委托，
// 现货委托内部再分 当前委托 / 历史委托。卡片列表，按时间倒序，不做筛选。
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import DefaultLayout from '../components/DefaultLayout.vue'
import { useAuth } from '../composables/useAuth.js'
import { useAuthModal } from '../composables/useAuthModal.js'
import { useChatNotify } from '../composables/useChatNotify.js'
import { listC2COrders, listSpotOrders, listSpotOrderHistory } from '../lib/api.js'
import { fmtCNY, fmtPerUnit, fmtTime, p2 } from '../lib/format.js'
import { payName } from '#fund/utils/fund.js'
import { baseOf, c2cStatusMeta, SPOT_STATUS_META } from '../data/site.js'

const { state: auth } = useAuth()
const { open: openAuthModal } = useAuthModal()
// 每笔订单的未读数来自全局通知通道；进列表页时再向 REST 要一次，保证显示的是当前值。
const { byOrder: unreadByOrder, refresh: refreshUnread } = useChatNotify()

const tab = ref('c2c')        // 'c2c' | 'spot'
const spotTab = ref('open')   // 'open' | 'history'

// 三条列表各自持有 state，切标签时互不覆盖。
// 工厂建在组件内（不是模块级单例）：离开 /orders 即丢弃，缓存不会活过登出。
function makeList(fetcher) {
  const items = ref([])
  const loading = ref(false)
  const error = ref('')
  let loaded = false          // 只用于去重，不需要驱动视图
  let gen = 0                 // 每次 reset 递增，用来丢弃过期响应

  function reset() {
    gen++
    items.value = []
    loading.value = false
    error.value = ''
    loaded = false
  }

  async function load(token, force = false) {
    if (!token) { reset(); return }
    if (loading.value || (loaded && !force)) return
    const my = gen
    loading.value = true
    error.value = ''
    try {
      const data = await fetcher(token)
      if (my !== gen) return                  // 期间已登出或重置，丢弃这次结果
      items.value = data.orders || []
      loaded = true
    } catch (e) {
      if (my !== gen) return
      items.value = []
      error.value = e.message || '加载失败'
    } finally {
      if (my === gen) loading.value = false
    }
  }

  return { items, loading, error, load, reset }
}

const c2cList = makeList(listC2COrders)
const openList = makeList(listSpotOrders)
const histList = makeList(listSpotOrderHistory)
const allLists = [c2cList, openList, histList]

const active = computed(() =>
  tab.value === 'c2c' ? c2cList : (spotTab.value === 'open' ? openList : histList))

// 摊平成顶层 ref：模板里绑 active.items 拿到的是 RefImpl，v-for 会去迭代它的内部字段。
const items = computed(() => active.value.items.value)
const loading = computed(() => active.value.loading.value)
const error = computed(() => active.value.error.value)

// 切标签：computed 返回的是另一个列表对象，watcher 才会触发。
// immediate 顺带解决「进页面就已经登录」时的首次加载。
watch(active, l => { l.load(auth.token) }, { immediate: true })

// 登录 / 登出：三个缓存全清，再拉当前标签页。
// 不清的话换个账号登录会看到上一个账号的订单。
watch(() => auth.token, t => {
  for (const l of allLists) l.reset()
  if (t) active.value.load(t)
})

function reload() { active.value.load(auth.token, true) }

// ---------- 状态 ----------
// 后端目前只会写入 pending（没有定时任务把它改成 expired），所以到点未付款的单子在库里
// 仍然是 pending。显示用的状态必须在客户端按 expires_at 推导，否则每张卡都是「待付款」。
const now = ref(Date.now())
let timer = null
onMounted(() => {
  timer = setInterval(() => { now.value = Date.now() }, 1000)
  refreshUnread()
})
onUnmounted(() => { clearInterval(timer) })

function expireAt(o) { return new Date(o.expires_at).getTime() || 0 }
function displayStatus(o) {
  return o.status === 'pending' && expireAt(o) <= now.value ? 'expired' : o.status
}
function c2cMeta(o) {
  // my_side 是查看者视角：对手方看到的买卖方向与订单表里的 side 相反。
  return c2cStatusMeta(displayStatus(o), o.my_side || o.side)
}
function spotMeta(o) {
  return SPOT_STATUS_META[o.status] || { label: o.status, cls: 'neutral' }
}
// 只有「待付款且未到点」才显示剩余时间
function live(o) { return o.status === 'pending' && expireAt(o) > now.value }
function remain(o) {
  const s = Math.max(0, Math.floor((expireAt(o) - now.value) / 1000))
  return p2(Math.floor(s / 60)) + ':' + p2(s % 60)
}

// ---------- 展示用格式化 ----------
function c2cName(o) { return ((o.my_side || o.side) === 'buy' ? '买入 ' : '卖出 ') + o.asset }
function c2cSub(o) { return payName(o.pay_method) + 'C2C' }
function spotName(o) { return baseOf(o.symbol) + ' / USDT' }
function spotSub(o) { return (o.type === 'market' ? '市价' : '限价') + ' · ' + fmtTime(o.created_at) }
function spotPrice(o) {
  // 市价单后端 price 落库为 0，直接格式化会显示成「0.00」，读起来像个真实报价
  return o.type === 'market' ? '市价' : fmtPerUnit(Number(o.price))
}
function spotFilled(o) {
  // filled_quantity 为 0 是常态（挂单未成交 / 已撤销），显示「已成交 0 / 0.5」容易被误读
  return Number(o.filled_quantity) > 0 ? `${o.filled_quantity} / ${o.quantity}` : '未成交'
}

// ---------- 空态 ----------
const EMPTY = {
  c2c:     { t: '还没有订单', s: '在一键买币页选择币种与金额，下单后订单会出现在这里。', cta: '去一键买币', to: '/coins' },
  open:    { t: '暂无当前委托', s: '挂单中的委托会显示在这里，成交或撤销后归入历史委托。', cta: '去交易', to: '/trade' },
  history: { t: '暂无历史委托', s: '已成交或已撤销的委托会保留在这里。', cta: '去交易', to: '/trade' }
}
const empty = computed(() =>
  tab.value === 'c2c' ? EMPTY.c2c : (spotTab.value === 'open' ? EMPTY.open : EMPTY.history))
</script>

<template>
  <DefaultLayout risk="风险提示：C2C 交易由买卖双方线下转账完成，请勿向陌生人转账，谨防诈骗。">
    <section class="wrap">
      <div class="order-page">
        <div class="order-head">
          <h1>订单</h1>
        </div>

        <!-- 未登录：进来只能靠直接输 URL，所以给一张引导卡而不是空列表 -->
        <div v-if="!auth.token" class="order-card order-center">
          <h2 class="oc-title">请先登录</h2>
          <p class="oc-sub">登录后即可查看您的 C2C 法币订单与现货委托。</p>
          <button class="btn btn-primary btn-block" type="button" @click="openAuthModal('login')">登录</button>
        </div>

        <template v-else>
          <div class="otabs">
            <button type="button" :class="{ on: tab === 'c2c' }" @click="tab = 'c2c'">C2C 法币订单</button>
            <button type="button" :class="{ on: tab === 'spot' }" @click="tab = 'spot'">现货委托</button>
          </div>
          <div v-if="tab === 'spot'" class="otabs sub">
            <button type="button" :class="{ on: spotTab === 'open' }" @click="spotTab = 'open'">当前委托</button>
            <button type="button" :class="{ on: spotTab === 'history' }" @click="spotTab = 'history'">历史委托</button>
          </div>

          <div v-if="loading" class="order-card order-center">
            <span class="order-spin"></span>
            <p class="oc-sub">正在加载订单…</p>
          </div>

          <div v-else-if="error" class="order-card order-center">
            <h2 class="oc-title">列表加载失败</h2>
            <p class="oc-sub">{{ error }}</p>
            <div class="oc-actions">
              <button class="btn btn-ghost" type="button" @click="reload">重试</button>
            </div>
          </div>

          <div v-else-if="!items.length" class="order-card order-center">
            <div class="orders-empty-ic">∅</div>
            <h2 class="oc-title">{{ empty.t }}</h2>
            <p class="oc-sub">{{ empty.s }}</p>
            <NuxtLink class="btn btn-primary" :to="empty.to">{{ empty.cta }}</NuxtLink>
          </div>

          <!-- C2C：整张卡是链接，点进已有的订单详情页 -->
          <div v-else-if="tab === 'c2c'" class="orders-list">
            <NuxtLink
              v-for="o in items"
              :key="o.order_no"
              class="order-card orders-card"
              :to="'/order/' + o.order_no"
            >
              <div class="oc-top">
                <div class="oc-main">
                  <!-- 币种 + 支付方式同行，支付方式跟在名称右边 -->
                  <div class="oc-name">
                    <span>{{ c2cName(o) }}</span>
                    <span
                      v-if="unreadByOrder[o.order_no]"
                      class="oc-unread"
                      :title="`${unreadByOrder[o.order_no]} 条未读消息`"
                    >{{ unreadByOrder[o.order_no] > 99 ? '99+' : unreadByOrder[o.order_no] }}</span>
                    <span class="oc-sub">{{ c2cSub(o) }}</span>
                  </div>
                </div>
                <div class="oc-side">
                  <!-- 倒计时紧挨状态徽标左侧：只有「待付款且未到点」才存在 -->
                  <span v-if="live(o)" class="oc-remain mono">剩余 {{ remain(o) }}</span>
                  <span class="badge" :class="c2cMeta(o).cls">{{ c2cMeta(o).label }}</span>
                </div>
              </div>
              <div class="oc-row oc-row3">
                <div class="cell"><span class="k">数量</span><span class="v mono">{{ o.quantity }} {{ o.asset }}</span></div>
                <div class="cell"><span class="k">金额</span><span class="v mono">¥ {{ fmtCNY(Number(o.amount)) }}</span></div>
                <div class="cell"><span class="k">单价</span><span class="v mono">¥ {{ fmtPerUnit(Number(o.price)) }} / {{ o.asset }}</span></div>
              </div>
              <!-- 页脚：订单号靠左，下单时间靠右 -->
              <div class="oc-foot">
                <span class="oc-no mono">{{ o.order_no }}</span>
                <span class="oc-time mono">{{ fmtTime(o.created_at) }}</span>
              </div>
            </NuxtLink>
          </div>

          <!-- 现货：没有详情页，卡片不可点 -->
          <div v-else class="orders-list">
            <div v-for="o in items" :key="o.id" class="order-card orders-card">
              <div class="oc-top">
                <div class="oc-main">
                  <div class="oc-name">{{ spotName(o) }}</div>
                  <div class="oc-sub">{{ spotSub(o) }}</div>
                </div>
                <span class="badge" :class="spotMeta(o).cls">{{ spotMeta(o).label }}</span>
              </div>
              <div class="oc-rows">
                <div class="oc-row"><span class="k">价格</span><span class="v mono">{{ spotPrice(o) }}</span></div>
                <div class="oc-row"><span class="k">数量</span><span class="v mono">{{ o.quantity }}</span></div>
                <div class="oc-row"><span class="k">已成交</span><span class="v mono">{{ spotFilled(o) }}</span></div>
              </div>
            </div>
          </div>
        </template>
      </div>
    </section>
  </DefaultLayout>
</template>
