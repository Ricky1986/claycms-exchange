<script setup>
import { ref, watch, onBeforeUnmount } from 'vue'
import { useAuthModal } from '../composables/useAuthModal.js'
import { useAuth } from '../composables/useAuth.js'

const { state, close, toggle } = useAuthModal()
const { login, register } = useAuth()

const email = ref('')
const password = ref('')
const error = ref('')
const submitting = ref(false)

function onKeydown(e) {
  if (e.key === 'Escape') close()
}

watch(
  () => state.open,
  (v) => {
    if (v) document.addEventListener('keydown', onKeydown)
    else document.removeEventListener('keydown', onKeydown)
  }
)

// 切换登录/注册时清空错误提示，避免残留
watch(() => state.mode, () => { error.value = '' })

onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))

async function onSubmit() {
  error.value = ''
  if (!email.value.trim() || !password.value) {
    error.value = '请输入邮箱和密码'
    return
  }
  submitting.value = true
  try {
    if (state.mode === 'login') {
      await login(email.value.trim(), password.value)
    } else {
      await register(email.value.trim(), password.value)
    }
    email.value = ''
    password.value = ''
    close()
  } catch (e) {
    error.value = e.message || '操作失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="state.open" class="modal-backdrop" @click.self="close">
        <div class="modal-card auth-card">
          <button class="modal-close" aria-label="关闭" @click="close">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18M6 6l12 12"/></svg>
          </button>

          <!-- 登录 -->
          <template v-if="state.mode === 'login'">
            <h1>欢迎回来</h1>
            <p class="sub">登录你的 ClayCMS 交易所账户。</p>

            <form @submit.prevent="onSubmit">
              <div class="form-field">
                <label>邮箱地址</label>
                <div class="control">
                  <span class="ic">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 7-10 6L2 7"/></svg>
                  </span>
                  <input v-model="email" type="email" placeholder="you@example.com" autocomplete="email" />
                </div>
              </div>

              <div class="form-field">
                <label>密码</label>
                <div class="control">
                  <span class="ic">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="10" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                  </span>
                  <input v-model="password" type="password" placeholder="••••••••" autocomplete="current-password" />
                </div>
              </div>

              <div class="form-row">
                <label style="display:flex;align-items:center;gap:8px;cursor:pointer;"><input type="checkbox" checked style="accent-color:var(--accent);" /> 记住我</label>
                <a href="#">忘记密码？</a>
              </div>

              <p v-if="error" class="form-error">{{ error }}</p>

              <button class="btn btn-primary btn-block" type="submit" :disabled="submitting">
                {{ submitting ? '登录中…' : '登录' }}
              </button>
            </form>

            <p class="auth-foot">还没有账户？<a href="#" @click.prevent="toggle">注册</a></p>
          </template>

          <!-- 注册 -->
          <template v-else>
            <h1>创建你的账户</h1>
            <p class="sub">几分钟即可开始交易——完全免费。</p>

            <form @submit.prevent="onSubmit">
              <div class="form-field">
                <label>邮箱地址</label>
                <div class="control">
                  <span class="ic">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 7-10 6L2 7"/></svg>
                  </span>
                  <input v-model="email" type="email" placeholder="you@example.com" autocomplete="email" />
                </div>
              </div>

              <div class="form-field">
                <label>密码</label>
                <div class="control">
                  <span class="ic">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="10" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                  </span>
                  <input v-model="password" type="password" placeholder="至少 8 个字符" autocomplete="new-password" />
                </div>
              </div>

              <div class="form-row" style="align-items:flex-start;">
                <label style="display:flex;align-items:flex-start;gap:8px;font-size:12px;cursor:pointer;line-height:1.5;"><input type="checkbox" checked style="accent-color:var(--accent);margin-top:2px;" /> 我已同意 <a href="/terms" target="_blank" rel="noopener noreferrer" @click.stop>服务条款</a> 与 <a href="/privacy" target="_blank" rel="noopener noreferrer" @click.stop>隐私政策</a>。</label>
              </div>

              <p v-if="error" class="form-error">{{ error }}</p>

              <button class="btn btn-primary btn-block" type="submit" :disabled="submitting">
                {{ submitting ? '创建中…' : '创建账户' }}
              </button>
            </form>

            <p class="auth-foot">已有账户？<a href="#" @click.prevent="toggle">登录</a></p>
          </template>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
