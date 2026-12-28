import { createApp } from 'vue'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { router } from './router'
import App from './App.vue'
import '@fontsource-variable/plus-jakarta-sans/wght.css'
import './style.css'
import { setFeaturesChangedHandler, setUnauthorizedRedirect } from './composables/auth/session'
import { hasFeature } from './composables/auth/features'
import { refreshAuthSession, resolveAuthSession } from './composables/auth/useAuth'
import { clearAllCaches, queryClient } from './api/queryClient'
import './api/workout/queries'
import { initTheme } from './composables/useTheme'
import { clearExpiredUserStorage } from './utils/userStorage'

// After a deploy, a tab still running the previous build asks for chunks
// that no longer exist. Reload once to pick up the new build instead of
// surfacing "error loading dynamically imported module". The timestamp
// guard stops a reload loop if a chunk is genuinely missing.
window.addEventListener('vite:preloadError', (event) => {
  const key = 'st:chunk-reload-at'
  let last = 0
  try {
    last = Number(sessionStorage.getItem(key)) || 0
    sessionStorage.setItem(key, String(Date.now()))
  } catch {
    // storage unavailable: still reload, the guard just can't apply
  }
  if (Date.now() - last < 10_000) return
  event.preventDefault()
  window.location.reload()
})

setUnauthorizedRedirect(() => {
  // Session expired: drop the previous user's cached data before the sign-in page.
  clearAllCaches()
  clearExpiredUserStorage()
  if (router.currentRoute.value.name === 'signin') return
  void router.push({
    name: 'signin',
    query: { redirect: router.currentRoute.value.fullPath },
  })
})

// An admin changed this user's features since /auth/me (a feature_disabled 403 or a changed
// X-Features header): pick up the new list (the nav follows) and leave the page if it's now off.
setFeaturesChangedHandler(async () => {
  await refreshAuthSession()
  if (!hasFeature(router.currentRoute.value.meta.feature)) void router.replace({ name: 'gym' })
})

initTheme()

const app = createApp(App)

app.use(router)
app.use(VueQueryPlugin, { queryClient })

// The landing route's queries start in the router's first `beforeEach` (see router/index.ts).
void resolveAuthSession().then(() => {
  app.mount('#app')
})
