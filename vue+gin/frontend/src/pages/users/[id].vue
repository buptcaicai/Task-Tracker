<template>
   <v-app>
      <v-main class="d-flex align-center justify-center">
         <v-container max-width="800">
            <!-- Loading Overlay -->
            <v-overlay v-model="loading" class="align-center justify-center" persistent>
               <v-progress-circular indeterminate size="64" color="primary"></v-progress-circular>
               <div class="mt-4 text-h6">Loading user details...</div>
            </v-overlay>

            <!-- Content -->
            <v-row class="mb-4">
               <v-col cols="12">
                  <div class="d-flex align-center justify-space-between mb-4">
                     <h1 class="text-h4">Edit User</h1>
                     <v-btn
                        color="secondary"
                        variant="outlined"
                        prepend-icon="mdi-arrow-left"
                        @click="goBack"
                     >
                        Back to Users
                     </v-btn>
                  </div>

                  <!-- Loading Skeleton -->
                  <v-skeleton-loader v-if="loading" type="card" class="mx-auto"></v-skeleton-loader>

                  <!-- User Edit Form -->
                  <v-card v-else class="pa-6">
                     <v-form @submit.prevent="saveUser" ref="form">
                        <v-row>
                           <v-col cols="12" md="6">
                              <v-text-field
                                 v-model="userForm.username"
                                 label="Username"
                                 :rules="[rules.required, rules.username]"
                                 variant="outlined"
                                 prepend-inner-icon="mdi-account"
                                 :disabled="saving"
                                 required
                              ></v-text-field>
                           </v-col>

                           <v-col cols="12">
                              <v-select
                                 v-model="userForm.roles"
                                 label="User Roles"
                                 :items="availableRoles"
                                 multiple
                                 chips
                                 variant="outlined"
                                 prepend-inner-icon="mdi-shield-account"
                                 :disabled="saving"
                                 :rules="[rules.required]"
                                 required
                              >
                                 <template #selection="{ item }">
                                    <v-chip
                                       :color="item.value === 'admin' ? 'error' : 'success'"
                                       variant="outlined"
                                       size="small"
                                    >
                                       {{ item.title }}
                                    </v-chip>
                                 </template>
                                 <template #item="{ item, props }">
                                    <v-list-item v-bind="props">
                                       <template #prepend>
                                          <v-icon
                                             :color="item.value === 'admin' ? 'error' : 'success'"
                                             :icon="item.value === 'admin' ? 'mdi-shield-crown' : 'mdi-account'"
                                          ></v-icon>
                                       </template>
                                       <v-list-item-title>{{ item.title }}</v-list-item-title>
                                    </v-list-item>
                                 </template>
                              </v-select>
                           </v-col>



                           <v-col cols="12">
                              <v-divider class="my-4"></v-divider>
                              
                              <div class="d-flex gap-4">
                                 <v-btn
                                    type="submit"
                                    color="primary"
                                    size="large"
                                    :loading="saving"
                                    :disabled="!isFormValid"
                                    prepend-icon="mdi-content-save"
                                 >
                                    {{ saving ? 'Saving...' : 'Save Changes' }}
                                 </v-btn>
                                 
                                 <v-btn
                                    color="secondary"
                                    variant="outlined"
                                    size="large"
                                    :disabled="saving"
                                    @click="resetForm"
                                    prepend-icon="mdi-refresh"
                                 >
                                    Reset
                                 </v-btn>
                                 
                                 <v-btn
                                    color="error"
                                    variant="outlined"
                                    size="large"
                                    :disabled="saving"
                                    @click="deleteUser"
                                    prepend-icon="mdi-delete"
                                 >
                                    Delete User
                                 </v-btn>
                              </div>
                           </v-col>
                        </v-row>
                     </v-form>
                  </v-card>

                  <!-- Success Snackbar -->
                  <v-snackbar
                     v-model="showSuccess"
                     color="success"
                     timeout="3000"
                     location="top"
                  >
                     User updated successfully!
                     <template #actions>
                        <v-btn
                           color="white"
                           variant="text"
                           @click="showSuccess = false"
                        >
                           Close
                        </v-btn>
                     </template>
                  </v-snackbar>

                  <!-- Error Snackbar -->
                  <v-snackbar
                     v-model="showError"
                     color="error"
                     timeout="5000"
                     location="top"
                  >
                     {{ errorMessage }}
                     <template #actions>
                        <v-btn
                           color="white"
                           variant="text"
                           @click="showError = false"
                        >
                           Close
                        </v-btn>
                     </template>
                  </v-snackbar>

                  <!-- Delete Confirmation Dialog -->
                  <v-dialog v-model="showDeleteDialog" max-width="400">
                     <v-card>
                        <v-card-title class="text-h5">
                           <v-icon color="error" class="mr-2">mdi-alert</v-icon>
                           Confirm Delete
                        </v-card-title>
                        <v-card-text>
                           Are you sure you want to delete user <strong>{{ userForm.username }}</strong>? 
                           This action cannot be undone.
                        </v-card-text>
                        <v-card-actions>
                           <v-spacer></v-spacer>
                           <v-btn
                              color="secondary"
                              variant="outlined"
                              @click="showDeleteDialog = false"
                           >
                              Cancel
                           </v-btn>
                           <v-btn
                              color="error"
                              :loading="deleting"
                              @click="confirmDelete"
                           >
                              Delete
                           </v-btn>
                        </v-card-actions>
                     </v-card>
                  </v-dialog>
               </v-col>
            </v-row>
         </v-container>
      </v-main>
   </v-app>
</template>

<script setup lang="ts">
definePage({
   meta: {
      requiresRoles: ['admin']
   },
});

import { authService } from '@/auth';
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// Define User interface
interface User {
   id: number
   username: string
   roles: string[]
}

const route = useRoute()
const router = useRouter()

// Form data
const userForm = ref<User>({
   id: 0,
   username: '',
   roles: []
})

// Available roles
const availableRoles = [
   { title: 'User', value: 'user' },
   { title: 'Admin', value: 'admin' }
]

// Form validation rules
const rules = {
   required: (value: any) => !!value || 'This field is required',
   username: (value: string) => {
      if (!value) return true
      return value.length >= 3 || 'Username must be at least 3 characters'
   }
}

// State management
const loading = ref(true)
const saving = ref(false)
const deleting = ref(false)
const showSuccess = ref(false)
const showError = ref(false)
const showDeleteDialog = ref(false)
const errorMessage = ref('')
const form = ref()

const userId = String((route.params as { id?: string }).id ?? '')
if (!userId) {
    throw new Error('User ID is missing in route parameters')
}


// Computed properties
const isFormValid = computed(() => {
   return userForm.value.username && 
          userForm.value.roles.length > 0
})

// Load user data
async function loadUser() {
   try {
      loading.value = true
      // Safely access route.params.id with optional chaining and fallback
      
      const response = await fetch(`${import.meta.env.VITE_API_URL}/api/v1/users/${userId}`, {
         method: 'GET',
         headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${authService.getToken()}`
         }
      })
      
      if (!response.ok) {
         throw new Error('Failed to load user')
      }
      
      const data = await response.json()
      userForm.value = data.user
   } catch (error) {
      console.error('Failed to load user:', error)
      errorMessage.value = 'Failed to load user details'
      showError.value = true
   } finally {
      loading.value = false
   }
}

// Save user changes
async function saveUser() {
   try {
      const { valid } = await form.value.validate()
      if (!valid) return
      
      saving.value = true
      
      const response = await fetch(`${import.meta.env.VITE_API_URL}/api/v1/users/${userId}`, {
         method: 'PUT',
         headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${authService.getToken()}`
         },
         body: JSON.stringify(userForm.value)
      })
      
      if (!response.ok) {
         throw new Error('Failed to update user')
      }
      
      showSuccess.value = true
   } catch (error) {
      console.error('Failed to save user:', error)
      errorMessage.value = 'Failed to save user changes'
      showError.value = true
   } finally {
      saving.value = false
   }
}

// Reset form to original values
async function resetForm() {
   await loadUser()
}

// Delete user
function deleteUser() {
   showDeleteDialog.value = true
}

// Confirm delete
async function confirmDelete() {
   try {
      deleting.value = true
      
      const response = await fetch(`${import.meta.env.VITE_API_URL}/api/v1/users/${userId}`, {
         method: 'DELETE',
         headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${authService.getToken()}`
         }
      })
      
      if (!response.ok) {
         throw new Error('Failed to delete user')
      }
      
      showDeleteDialog.value = false
      router.push('/users')
   } catch (error) {
      console.error('Failed to delete user:', error)
      errorMessage.value = 'Failed to delete user'
      showError.value = true
   } finally {
      deleting.value = false
   }
}

// Navigation
function goBack() {
   router.push('/users')
}

// Load data when component mounts
onMounted(() => {
   loadUser()
})
</script>

<style scoped>
.v-application {
   background: #e3f2fd !important;
}

.v-card {
   box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.gap-4 {
   gap: 16px;
}
</style>
