<template>
  <v-app>
   <v-main>
      <v-container class="d-flex justify-center align-center" style="height: 100vh;">
         <v-card width="400" elevation="8">
            <v-card-title class="justify-center" style="color: #1976d2;">
               Register
            </v-card-title>
            <v-card-text v-if="status === 'success'">
               <v-alert type="success">
                  Registered as {{ username }} with roles: {{ userRoles }}
               <div class="mt-3 text-center">
                  <v-btn text color="primary" to="/login">
                     Back to Login
                  </v-btn>
               </div>
               </v-alert>
            </v-card-text>
            <v-card-text v-if="status === 'error'">
               <v-alert type="error">
                  {{ errorMessage }}
                  <div class="mt-3 text-center">
                     <v-btn text color="primary" @click="resetForm">
                        Back to Register
                     </v-btn>
                  </div>
               </v-alert>
            </v-card-text>
            <v-card-text v-if="status === 'initial' || status === 'loading'">
               <v-form ref="form" v-model="valid" lazy-validation>
                  <v-text-field
                     v-model="username"
                     :rules="usernameRules"
                     label="Username"
                     prepend-inner-icon="mdi-account"
                     color="light-blue lighten-1"
                     required
                     outlined
                     dense
                  ></v-text-field>
                  <v-text-field
                     v-model="password"
                     :rules="passwordRules"
                     label="Password"
                     prepend-inner-icon="mdi-lock"
                     color="light-blue lighten-1"
                     type="password"
                     required
                     outlined
                     dense
                  ></v-text-field>
                  <v-label class="mb-2" style="font-weight: 500;">User Roles</v-label>
                  <v-row dense>
                     <v-col cols="12" sm="6">
                        <v-checkbox
                           v-model="userRoles"
                           :rules="rolesRules"
                           label="User"
                           value="user"
                           color="light-blue lighten-1"
                           required
                           hide-details
                        ></v-checkbox>
                     </v-col>
                     <v-col cols="12" sm="6">
                        <v-checkbox
                           v-model="userRoles"
                           :rules="rolesRules"
                           label="Admin"
                           value="admin"
                           color="light-blue lighten-1"
                           required
                           hide-details
                        ></v-checkbox>
                     </v-col>
                  </v-row>
                  <v-btn
                     :disabled="!valid"
                     color="light-blue lighten-1"
                     class="mt-4"
                     block
                     @click="register"
                  >
                     {{ status === 'loading' ? 'Registering...' : 'Register' }}
                  </v-btn>
               </v-form>
            </v-card-text>
         </v-card>
      </v-container>
   </v-main>
  </v-app>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const username = ref('')
const password = ref('')
const userRoles = ref(['user'])
const valid = ref(false)

const status = ref('initial') // initial, loading, success, error
const errorMessage = ref('')

const usernameRules = [
   (v: string) => !!v || 'Username is required'
]
const passwordRules = [
   (v: string) => !!v || 'Password is required'
]
const rolesRules = [
   (v: string[]) => v.length > 0 || 'User roles are required'
]

type RegisterResponse = {
   success: boolean
   user?: {
      id: string
      username: string
      roles: string[]
   }
   message?: string
   error?: string
}

function resetForm() {
   username.value = ''
   password.value = ''
   userRoles.value = ['user']
   valid.value = false
   status.value = 'initial'
}

async function register() {
   if (valid.value) {
      try {
         status.value = 'loading'
         const response = await fetch(`${import.meta.env.VITE_API_URL}/api/v1/auth/register`, {
            method: 'POST',
            body: JSON.stringify({ username: username.value, password: password.value, roles: userRoles.value })
         })
    
         if (!response.ok) {
            throw new Error(response.statusText)
         }
         status.value = 'success'
      } catch (error) {
         status.value = 'error'
         errorMessage.value = error instanceof Error ? error.message : 'An unknown error occurred'
      }
   }
}
</script>

<style scoped>
.v-application {
   background: #e3f2fd !important;
}
</style>
