import { reactive, readonly } from 'vue'

const state = reactive({
  open: false,
  mode: 'login' // 'login' | 'signup'
})

export function useAuthModal() {
  function open(mode = 'login') {
    state.mode = mode === 'signup' ? 'signup' : 'login'
    state.open = true
  }
  function close() {
    state.open = false
  }
  function toggle() {
    state.mode = state.mode === 'login' ? 'signup' : 'login'
  }
  return { state: readonly(state), open, close, toggle }
}
