<script setup>
// 站内通用提示 / 二次确认弹窗：一句文案 + 一个或两个按钮。
// 壳子直接复用主站那套全局样式（.modal-backdrop / .modal-card / modal 过渡，见 styles/main.css），
// 内容样式 .demo-card / .demo-title / .demo-text / .demo-actions 在 styles/orders.css 里，
// 所以观感与登录弹窗 AuthModal 一致，orders / terminal 两个页面都能用。
//
// 两种用法，区别只在 confirm：
//   提示（默认）—— 点「确定」由本组件自己关窗，父组件只需给 text 和 @close；
//   二次确认     —— confirm 为真时多一个取消按钮，且「确定」只 emit('ok')，
//                   关不关、什么时候关由父组件定（跑接口期间保持 busy，弹窗不关，
//                   失败时还能把文案换成错误提示，见 OrderView 的撤单）。
import { watch, onBeforeUnmount } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '提示' },
  text: { type: String, default: '' },
  okText: { type: String, default: '确定' },
  cancelText: { type: String, default: '暂不取消' },
  confirm: { type: Boolean, default: false },
  danger: { type: Boolean, default: false },   // 「确定」用红色（不可逆操作）
  busy: { type: Boolean, default: false }      // ok 处理中：两个按钮都禁用，避免连点
})

const emit = defineEmits(['ok', 'close'])

function dismiss() {
  if (props.busy) return         // 请求进行中不让关，免得半路消失看不出结果
  emit('close')
}

// 二次确认要把「确定」交给父组件（可能是个请求），提示弹窗没有后续动作，直接关。
function onOk() {
  if (props.confirm) emit('ok')
  else dismiss()
}

// 与 AuthModal 一样支持 Esc 关闭，只在弹窗打开时挂监听。
// 监听的是「开没开」而不是文案本身：撤单失败会把一个提示换成另一个提示，
// 那种情况下弹窗一直开着、没有 false→true 的变化，不能再挂一次监听。
function onKeydown(e) {
  if (e.key === 'Escape') dismiss()
}
watch(() => props.open, (v) => {
  if (v) document.addEventListener('keydown', onKeydown)
  else document.removeEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" class="modal-backdrop" @click.self="dismiss">
        <div class="modal-card demo-card" role="dialog" aria-modal="true" aria-labelledby="demo-title">
          <button class="modal-close" aria-label="关闭" :disabled="busy" @click="dismiss">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18M6 6l12 12"/></svg>
          </button>
          <h2 id="demo-title" class="demo-title">{{ title }}</h2>
          <p class="demo-text">{{ text }}</p>
          <div class="demo-actions">
            <button v-if="confirm" class="btn btn-ghost btn-block" type="button" :disabled="busy" @click="dismiss">{{ cancelText }}</button>
            <button
              :class="['btn', 'btn-block', danger ? 'btn-danger' : 'btn-primary']"
              type="button" :disabled="busy" @click="onOk"
            >{{ busy ? '处理中…' : okText }}</button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
