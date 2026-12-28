import { ref, computed, watch, onUnmounted } from 'vue'
import { getBuyOptions } from '../lib/buy.js'
import { BUY_ADAPTERS, adapterOf } from '../adapters/index.js'

// 一键买币的多渠道报价状态。
//
// 输入：币种、数量、登录令牌（都是 ref）。数量输入用 300ms 防抖，
// 每次请求带序号，慢响应回来时不会覆盖更新的报价。
//
// 未登录时不请求接口：给每个渠道一个 reason=login 的占位项，
// 用户仍能看到「有哪些支付方式」，点下单会先走登录弹窗。
export function useBuyChannels({ asset, quantity, token }) {
  const apiBase = useRuntimeConfig().public.apiBase

  const channels = ref([])
  const selected = ref(BUY_ADAPTERS[0].key)
  const loading = ref(false)
  const error = ref('')
  const picked = ref(false) // 用户是否手动选过渠道

  let timer = null
  let seq = 0

  const selectedChannel = computed(() => {
    return channels.value.find(c => c.key === selected.value) || channels.value[0]
  })
  const selectedAdapter = computed(() => {
    return selectedChannel.value?.meta || adapterOf(selected.value)
  })

  function placeholders(reason) {
    return BUY_ADAPTERS.map(a => ({
      key: a.key,
      asset: asset.value,
      enabled: false,
      reason,
      mode: a.key === 'p2p' ? 'p2p' : 'instant',
      meta: a
    }))
  }

  function decorate(list) {
    return list.map(ch => ({ ...ch, meta: adapterOf(ch.key) }))
  }

  // 首次加载或原来的选择不存在时，自动落到第一个可用渠道。
  // 用户手动选过之后不再自动改，否则「余额不足」的选项会被悄悄换掉。
  function choose(list) {
    const exists = list.some(c => c.key === selected.value)
    if (picked.value && exists) return
    const firstEnabled = list.find(c => c.enabled)
    selected.value = (firstEnabled || list[0] || { key: BUY_ADAPTERS[0].key }).key
  }

  async function refresh() {
    const qty = Number(quantity.value)
    if (!isFinite(qty) || qty <= 0) {
      channels.value = []
      error.value = ''
      return
    }
    if (!token.value) {
      channels.value = placeholders('login')
      error.value = ''
      return
    }

    const id = ++seq
    loading.value = true
    error.value = ''
    try {
      const data = await getBuyOptions(apiBase, token.value, {
        asset: asset.value,
        quantity: qty
      })
      if (id !== seq) return
      const list = decorate(data.channels || [])
      channels.value = list
      choose(list)
    } catch (e) {
      if (id !== seq) return
      channels.value = placeholders('unavailable')
      error.value = (e && e.message) || 'buy.error.request'
    } finally {
      if (id === seq) loading.value = false
    }
  }

  function schedule() {
    clearTimeout(timer)
    timer = setTimeout(refresh, 300)
  }

  function selectChannel(key) {
    picked.value = true
    selected.value = key
  }

  watch([asset, quantity, token], schedule, { immediate: true })

  onUnmounted(() => clearTimeout(timer))

  return {
    channels,
    selected,
    selectedChannel,
    selectedAdapter,
    loading,
    error,
    refresh,
    selectChannel
  }
}
