import { reactive, readonly } from 'vue'
import * as api from '../lib/api.js'

// 登录态单例：token + 当前用户，持久化到 localStorage，全站共享。
const TOKEN_KEY = 'cex_token'
const USER_KEY = 'cex_user'

function readToken() {
  try { return localStorage.getItem(TOKEN_KEY) || '' } catch { return '' }
}

function readStoredUser() {
  try { return JSON.parse(localStorage.getItem(USER_KEY)) || null } catch { return null }
}

const state = reactive({
  token: readToken(),
  user: readStoredUser()
})

function persist() {
  try {
    if (state.token) localStorage.setItem(TOKEN_KEY, state.token)
    else localStorage.removeItem(TOKEN_KEY)
    if (state.user) localStorage.setItem(USER_KEY, JSON.stringify(state.user))
    else localStorage.removeItem(USER_KEY)
  } catch {
    /* 隐私模式等场景下静默失败 */
  }
}

export function useAuth() {
  async function login(email, password) {
    const data = await api.login(email, password)
    state.token = data.token
    state.user = data.user
    persist()
  }

  async function register(email, password) {
    const data = await api.register(email, password)
    state.token = data.token
    state.user = data.user
    persist()
  }

  function logout() {
    state.token = ''
    state.user = null
    persist()
  }

  // 本地补全用户字段（如个人中心拿到的 display_name / created_at）。
  // 接口只返回一部分资料时用它合并，避免整个 user 被替换成残缺对象。
  function patchUser(patch) {
    if (!state.user) return
    state.user = { ...state.user, ...patch }
    persist()
  }

  return { state: readonly(state), login, register, logout, patchUser }
}
