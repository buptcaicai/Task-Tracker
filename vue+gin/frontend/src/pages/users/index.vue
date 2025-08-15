<template>
    <v-app>
        <v-main class="d-flex align-center justify-center">
            <v-container>
                <!-- Loading Overlay -->
                <v-overlay v-model="loading" class="align-center justify-center" persistent>
                    <v-progress-circular indeterminate size="64" color="primary"></v-progress-circular>
                    <div class="mt-4 text-h6">Loading users...</div>
                </v-overlay>

                <!-- Content -->
                <v-row class="mb-4">
                    <v-col cols="12">
                        <div class="d-flex align-center justify-space-between mb-4">
                            <h1 class="text-h4">Users Management</h1>
                            <v-chip v-if="loading" color="info" variant="outlined">
                                <v-icon start>mdi-loading</v-icon>
                                Loading...
                            </v-chip>
                        </div>

                        <!-- Loading Skeleton -->
                        <v-skeleton-loader v-if="loading" type="table" class="mx-auto"></v-skeleton-loader>

                        <!-- Users Table -->
                        <v-table v-else>
                            <thead>
                                <tr>
                                    <th>Username</th>
                                    <th>User Role</th>
                                    <th>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr v-for="user in users" :key="user.id">
                                    {{ console.log('user', user) }}
                                    <td>{{ user.username }}</td>
                                    <td>
                                        <v-chip :color="user.roles?.includes('admin') ? 'error' : 'success'"
                                            variant="outlined" size="small">
                                            {{ user.roles?.join(', ') }}
                                        </v-chip>
                                    </td>
                                    <td>
                                        <v-tooltip text="Edit user" location="top">
                                            <template #activator="{ props }">
                                                <v-icon v-bind="props" color="primary" class="mr-2" style="cursor:pointer;"
                                                    @click="editUser(user.id)">
                                                    mdi-pencil
                                                </v-icon>
                                            </template>
                                        </v-tooltip>
                                        <v-tooltip text="Delete user" location="top">
                                            <template #activator="{ props }">
                                                <v-icon v-bind="props" color="red" class="mr-2" style="cursor:pointer;"
                                                    @click="deleteUser(user.id)">
                                                    mdi-delete
                                                </v-icon>
                                            </template>
                                        </v-tooltip>
                                    </td>
                                </tr>
                            </tbody>
                        </v-table>

                        <!-- Empty State -->
                        <v-alert v-if="!loading && users.length === 0" type="info" variant="tonal" class="mt-4">
                            No users found.
                        </v-alert>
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
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

// Define User interface
interface User {
    id: number
    username: string
    roles: string[]
}

const router = useRouter()
const users = ref<User[]>([])
const loading = ref(true)
console.log('users', users.value)

// Simulate API call to load users
async function loadUsers() {
    try {
        loading.value = true
        const response = await fetch(`${import.meta.env.VITE_API_URL}/api/v1/users/`, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${authService.getToken()}`
            }
        })
        const data = await response.json()
        console.log('users data', data)
        users.value = data.users
    } catch (error) {
        console.error('Failed to load users:', error)
        // You could add error handling here
    } finally {
        loading.value = false
    }
}

async function deleteUser(id: number) {
    users.value = users.value.filter(user => user.id !== id)
    loading.value = true
    await new Promise(resolve => setTimeout(resolve, 2000))
    await fetch(`${import.meta.env.VITE_API_URL}/api/v1/users/${id}`, {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${authService.getToken()}`
        }
    })
    loadUsers()
}

function editUser(id: number) {
    router.push(`/users/${id}`)
}

// Load data when component mounts
onMounted(() => {
    loadUsers()
})
</script>

<style scoped>
.v-application {
    background: #e3f2fd !important;
}
</style>
