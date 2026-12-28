// 把 runtimeConfig.public.apiBase 注入 app/lib/api.js。
// api.js 是普通模块（不是 composable），不能直接调用 useRuntimeConfig()，
// 所以由插件在应用启动、任何页面挂载之前写进去；之后 api.js 里读的是普通变量。
import { setApiBase } from '~/lib/api.js'

export default defineNuxtPlugin(() => {
  setApiBase(useRuntimeConfig().public.apiBase)
})
