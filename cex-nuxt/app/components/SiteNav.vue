<script setup>
import { computed, watch } from 'vue'
import { NAV_LINKS } from '../data/site.js'
import { useAuthModal } from '../composables/useAuthModal.js'
import { useAuth } from '../composables/useAuth.js'
import { useChatNotify } from '../composables/useChatNotify.js'

const { open } = useAuthModal()
const { state: auth, logout } = useAuth()

// 全局未读：登录后保持一条通知 WebSocket，退出登录立刻断开并清空徽标。
const { total: unreadTotal, start: startChatNotify, stop: stopChatNotify } = useChatNotify()
watch(() => auth.token, (t) => {
  if (t) startChatNotify(t)
  else stopChatNotify()
}, { immediate: true })

// 「订单」带 authOnly，未登录时不显示；退出登录后 auth.user 变 null，这里会自动重算。
const links = computed(() => NAV_LINKS.filter(l => !l.authOnly || auth.user))

// sticky 默认开启（全站导航吸顶）；交易页传 :sticky="false"，让导航随页面滚走
defineProps({
  sticky: { type: Boolean, default: true }
})
</script>

<template>
  <nav class="navbar" :class="{ 'navbar-static': !sticky }">
    <div class="nav-inner">
      <NuxtLink class="logo" to="/">ClayCMS 交易所</NuxtLink>
      <div class="nav-links">
        <NuxtLink
          v-for="l in links"
          :key="l.to"
          :to="l.to"
          class="nav-link"
          :class="{ 'nav-link-right': l.right }"
          exact-active-class="active"
        >{{ l.label }}<span
          v-if="l.to === '/orders' && unreadTotal > 0"
          class="nav-badge"
          :title="`${unreadTotal} 条未读消息`"
        >{{ unreadTotal > 99 ? '99+' : unreadTotal }}</span></NuxtLink>
      </div>
      <div class="nav-actions">
        <template v-if="auth.user">
          <!-- 个人中心入口放在 nav-actions 而不是 NAV_LINKS：窄屏下 .nav-links 整块隐藏，
              只有这里还能点进账户页。 -->
          <NuxtLink class="nav-user" to="/account" title="账户、资产与安全设置">个人中心</NuxtLink>
          <button class="btn btn-ghost" type="button" @click="logout">退出</button>
        </template>
        <template v-else>
          <button class="btn btn-ghost" type="button" @click="open('login')">登录</button>
          <button class="btn btn-primary" type="button" @click="open('signup')">注册</button>
        </template>
      </div>
    </div>
  </nav>
</template>
