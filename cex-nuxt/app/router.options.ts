// 与原 vue-router 配置保持一致：每次切页回到顶部。
// Nuxt 会合并 app/router.options.ts 与默认路由选项。
export default {
  scrollBehavior() {
    return { top: 0 }
  }
}
