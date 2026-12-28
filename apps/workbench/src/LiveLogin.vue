<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ state: { busy: boolean; message: string } }>()
const emit = defineEmits<{ signIn: [login: string, password: string] }>()
const passwordField = ref<HTMLInputElement>()

function submit(event: SubmitEvent) {
  if (props.state.busy || !passwordField.value) return
  const form = event.currentTarget as HTMLFormElement
  const login = String(new FormData(form).get('login') ?? '').trim()
  const password = passwordField.value.value
  if (!login || !password) return
  passwordField.value.value = ''
  emit('signIn', login, password)
}
</script>

<template>
  <div class="entry-card-page">
    <main class="entry-card">
      <h1>登录 TiyLoop</h1>
      <form @submit.prevent="submit">
        <label>登录名
          <input name="login" autocomplete="username" autocapitalize="none" required :disabled="state.busy">
        </label>
        <label>密码
          <input ref="passwordField" name="password" type="password" autocomplete="current-password" required :disabled="state.busy">
        </label>
        <p v-if="state.message" class="validation" role="status">{{ state.message }}</p>
        <button type="submit" class="primary" :disabled="state.busy">{{ state.busy ? '正在登录' : '登录' }}</button>
      </form>
    </main>
  </div>
</template>

<style scoped>
:global(.entry-card-page) {
  min-height: 100dvh;
  display: grid;
  align-items: center;
  justify-items: center;
  padding: 16px;
}
:global(.entry-card) {
  width: min(100%, 380px);
  margin: 0;
  padding: 24px;
}
form, label { display: grid; gap: 8px; }
form { gap: 16px; margin-top: 20px; }
input {
  min-width: 0;
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 9px 12px;
}
.validation { padding: 0; }
.primary { justify-self: start; }
</style>
