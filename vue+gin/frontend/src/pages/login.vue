<template>
  <v-app>
    <v-main>
      <v-container class="d-flex justify-center align-center" style="height: 100vh;">
        <v-card width="400" elevation="8">
          <!-- Initial State -->
          <div v-if="status === 'initial'">
            <v-card-title class="justify-center" style="color: #1976d2;">
              Login
            </v-card-title>
            <v-card-text>
              <v-form ref="form" v-model="valid" lazy-validation>
                <v-text-field v-model="username" :rules="usernameRules" label="Username"
                  prepend-inner-icon="mdi-account" color="light-blue lighten-1" required outlined dense></v-text-field>
                <v-text-field v-model="password" :rules="passwordRules" label="Password" prepend-inner-icon="mdi-lock"
                  color="light-blue lighten-1" type="password" required outlined dense autocomplete="off"></v-text-field>
                <v-btn :disabled="!valid" color="light-blue lighten-1" class="mt-4" block @click="login">
                  Login
                </v-btn>
              </v-form>
            </v-card-text>
            <v-card-text>
              <div class="text-center mt-2">
                <span>Don't have an account?</span>
                <RouterLink to="/register" style="color: #1976d2; text-decoration: underline; margin-left: 4px;">
                  Register
                </RouterLink>
              </div>
            </v-card-text>
          </div>

          <!-- Loading State -->
          <div v-else-if="status === 'loading'">
            <v-card-title class="justify-center" style="color: #1976d2;">
              Logging In...
            </v-card-title>
            <v-card-text class="text-center">
              <v-progress-circular indeterminate color="light-blue lighten-1" size="64"
                class="mb-4"></v-progress-circular>
              <p class="text-body-1">Please wait while we authenticate your credentials...</p>
            </v-card-text>
          </div>

          <!-- Success State -->
          <div v-else-if="status === 'success'">
            <v-card-title class="justify-center" style="color: #4caf50;">
              <v-icon color="success" class="mr-2">mdi-check-circle</v-icon>
              Login Successful
            </v-card-title>
            <v-card-text class="text-center">
              <p class="text-body-1 mb-4">Welcome back, {{ username }}!</p>
              <CountDownRedirect />
            </v-card-text>
          </div>

          <!-- Error State -->
          <div v-else-if="status === 'error'">
            <v-card-title class="justify-center" style="color: #f44336;">
              <v-icon color="error" class="mr-2">mdi-alert-circle</v-icon>
              Login Error
            </v-card-title>
            <v-card-text class="text-center">
              <p class="text-body-1 mb-4 text-error">Please check your credentials and try again.</p>
              <v-btn color="error" @click="resetForm" block class="mb-2">
                Try Again
              </v-btn>
              <v-btn color="light-blue lighten-1" variant="outlined" @click="status = 'initial'" block>
                Back to Login
              </v-btn>
            </v-card-text>
          </div>
        </v-card>
      </v-container>
    </v-main>
  </v-app>
</template>

<script setup lang="ts">
import { authService } from '@/auth'
import { defineComponent, ref, h } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const username = ref('')
const password = ref('')
const valid = ref(false)
const status = ref('initial') // initial, loading, success, error

const usernameRules = [
  (v: string) => !!v || 'Username is required'
]
const passwordRules = [
  (v: string) => !!v || 'Password is required'
]

async function login() {
  if (valid.value) {
    try {
      status.value = 'loading'

      const response = await fetch(`${import.meta.env.VITE_API_URL}/api/v1/auth/login`, {
        method: 'POST',
        body: JSON.stringify({ username: username.value, password: password.value })
      })
      const data = await response.json()
      authService.login(data.user, data.token, data.refreshToken)
      if (!response.ok) {
        throw new Error(response.statusText)
      }
      status.value = 'success'
    } catch (error) {
      status.value = 'error'
    }
  }
}

function resetForm() {
  username.value = ''
  password.value = ''
  valid.value = false
  status.value = 'initial'
}

const CountDownRedirect = defineComponent(
  (props) => {
    const roles = authService.getRoles()!
    let nextPage
    if (roles.includes('admin')) {
      nextPage = '/users'
    } else {
      nextPage = '/tasks'
    }
    const count = ref(3)
    const interval = setInterval(() => {
      count.value--
      if (count.value === 0) {
        clearInterval(interval)
        router.push(nextPage)
      }
    }, 1000)
    return () => {
      return h('p', { class: 'text-body-1 mb-4' }, `Redirecting to ${nextPage}...in ${count.value} seconds`)
    }
  }
)

</script>

<style scoped>
.v-application {
  background: #e3f2fd !important;
}
</style>
