<template>
  <main class="flex min-h-screen items-center justify-center bg-gray-50 px-4 dark:bg-dark-900">
    <section class="w-full max-w-md rounded-xl border border-gray-200 bg-white p-8 shadow-sm dark:border-dark-600 dark:bg-dark-800">
      <h1 class="text-xl font-semibold text-gray-900 dark:text-gray-100">连接 jokerDeck 客户端</h1>
      <p v-if="!request" class="mt-4 text-red-600">授权链接无效，请回到 jokerDeck 重新发起登录。</p>
      <template v-else>
        <p class="mt-4 text-sm leading-6 text-gray-600 dark:text-gray-400">将当前登录账号连接到本机 jokerDeck，客户端可以读取账号余额、可用分组、Key 和模型。密码不会交给客户端。</p>
        <p class="mt-4 font-medium text-gray-900 dark:text-gray-100">{{ auth.user?.email || auth.user?.username }}</p>
        <p class="mt-2 text-sm text-gray-500">{{ request.callback }}</p>
        <p v-if="error" class="mt-4 text-sm text-red-600" role="alert">{{ error }}</p>
        <button type="button" class="mt-6 w-full rounded-lg bg-primary-500 px-4 py-3 font-medium text-white hover:bg-primary-600 disabled:opacity-50" :disabled="submitting" @click="authorize">{{ submitting ? '正在返回客户端…' : '确认并返回 jokerDeck' }}</button>
        <button type="button" class="mt-3 w-full rounded-lg px-4 py-2 text-gray-600 dark:text-gray-400" @click="router.push('/dashboard')">取消</button>
      </template>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { desktopLoginRequest } from '@/utils/desktopLogin'
const route = useRoute(), router = useRouter(), auth = useAuthStore()
const request = computed(() => desktopLoginRequest(route.query))
const submitting = ref(false), error = ref('')
async function authorize() {
  if (!request.value || submitting.value) return
  submitting.value = true
  try {
    await auth.refreshUser()
    if (!auth.token) throw new Error('登录已过期，请重新登录。')
    const form = document.createElement('form')
    form.method = 'POST'; form.action = request.value.callback
    form.enctype = 'application/x-www-form-urlencoded'
    for (const [name, value] of Object.entries({ state: request.value.state, access_token: auth.token, refresh_token: localStorage.getItem('refresh_token') || '' })) {
      const input = document.createElement('input'); input.type = 'hidden'; input.name = name; input.value = value; form.append(input)
    }
    document.body.append(form); form.submit()
  } catch (cause) { error.value = cause instanceof Error ? cause.message : '授权失败，请重试。'; submitting.value = false }
}
</script>
