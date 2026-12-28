<script setup>
// Sumsub WebSDK 2.0 弹窗。
//
// access token 由后端签发（secret 不下发前端），这里只负责：
//   1. 按需加载 static.sumsub.com 的 SDK 脚本；
//   2. 用 token 初始化并 launch 到容器里；
//   3. token 过期时通过 getToken 回调换新的。
//
// 没有配置 Sumsub 时父组件不会打开这个弹窗，会退回本机演示开关。
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  // () => Promise<string>，必须返回后端新签发的 access token
  getToken: { type: Function, required: true },
  // Sumsub 用 ISO 639-1；zh 对应简体中文
  lang: { type: String, default: 'zh' },
  // sandbox | production，仅用于界面提示
  mode: { type: String, default: 'sandbox' }
})
const emit = defineEmits(['close', 'status'])

const container = ref(null)
const loading = ref(false)
const error = ref('')

let sdkInstance = null
let sdkPromise = null
// 每次 launch/关闭递增，异步回调回来时据此丢弃过期会话
let session = 0

const modeLabel = computed(() => props.mode === 'production' ? 'Production' : 'Sandbox 演示环境')

function loadSdk() {
  if (typeof window === 'undefined') return Promise.reject(new Error('WebSDK 只能在浏览器中运行'))
  if (window.snsWebSdk) return Promise.resolve(window.snsWebSdk)
  if (sdkPromise) return sdkPromise

  sdkPromise = new Promise((resolve, reject) => {
    const existing = document.querySelector('script[data-sumsub-sdk]')
    if (existing) {
      existing.addEventListener('load', () => resolve(window.snsWebSdk))
      existing.addEventListener('error', () => reject(new Error('无法加载 Sumsub SDK')))
      return
    }

    const script = document.createElement('script')
    script.src = 'https://static.sumsub.com/idensic/static/sns-websdk-builder.js'
    script.async = true
    script.dataset.sumsubSdk = '1'
    script.onload = () => {
      if (window.snsWebSdk) resolve(window.snsWebSdk)
      else reject(new Error('Sumsub SDK 加载完成但未初始化'))
    }
    script.onerror = () => {
      script.remove()
      sdkPromise = null
      reject(new Error('无法加载 Sumsub SDK，请检查网络或代理'))
    }
    document.head.appendChild(script)
  })
  return sdkPromise
}

function destroySdk() {
  if (sdkInstance && typeof sdkInstance.destroy === 'function') {
    try { sdkInstance.destroy() } catch { /* SDK 已经销毁 */ }
  }
  sdkInstance = null
  if (container.value) container.value.innerHTML = ''
}

async function launch() {
  const my = ++session
  error.value = ''
  loading.value = true
  destroySdk()

  try {
    const token = await props.getToken()
    if (my !== session || !props.open) return

    const sdk = await loadSdk()
    if (my !== session || !props.open) return

    await nextTick()
    if (my !== session || !props.open) return
    if (!container.value) throw new Error('认证容器未就绪')

    sdkInstance = sdk
      .init(token, () => props.getToken())
      .withConf({ lang: props.lang, theme: 'dark' })
      .withOptions({ addViewportTag: false, adaptIframeHeight: true })
      .on('idCheck.onApplicantStatusChanged', (payload) => emit('status', payload))
      .on('idCheck.onApplicantVerificationCompleted', (payload) => emit('status', payload))
      .on('idCheck.onError', (e) => {
        error.value = (e && (e.message || e.error)) || 'Sumsub 返回了一个错误'
      })
      .build()

    sdkInstance.launch('#sumsub-websdk-container')
  } catch (e) {
    if (my === session) error.value = e.message || '无法启动实名认证'
  } finally {
    if (my === session) loading.value = false
  }
}

function close() {
  emit('close')
}

watch(() => props.open, (open) => {
  if (open) launch()
  else {
    session++
    destroySdk()
  }
}, { immediate: true })

onBeforeUnmount(() => {
  session++
  destroySdk()
})
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" class="modal-backdrop kyc-backdrop" @click.self="close">
        <div class="modal-card kyc-modal" role="dialog" aria-modal="true" aria-labelledby="kyc-modal-title">
          <div class="kyc-head">
            <div class="kyc-head-main">
              <h2 id="kyc-modal-title" class="acct-modal-title">身份认证</h2>
              <p class="kyc-sub">{{ modeLabel }} · 证件资料由 Sumsub 直接处理</p>
            </div>
            <button class="modal-close" type="button" aria-label="关闭" @click="close">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18M6 6l12 12"/></svg>
            </button>
          </div>

          <div v-if="error" class="kyc-error">
            <b>认证暂时无法进行</b>
            <p>{{ error }}</p>
            <button class="btn btn-ghost btn-sm" type="button" @click="launch">重试</button>
          </div>

          <div class="kyc-body">
            <div id="sumsub-websdk-container" ref="container" class="kyc-container" :class="{ hidden: !!error }"></div>
            <div v-if="loading && !error" class="kyc-loading">
              <span class="kyc-spinner" aria-hidden="true"></span>
              正在连接 Sumsub…
            </div>
          </div>

          <p class="kyc-foot">
            {{ mode === 'production'
              ? '审核结果由 Sumsub 给出，通过后本站才会把账户标记为已认证。'
              : 'Sandbox 只用于联调，不会产生真实核验结果；请使用 Sumsub 官方测试证件。' }}
          </p>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
