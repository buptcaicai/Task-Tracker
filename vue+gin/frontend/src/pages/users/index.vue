<template>
    <v-app>
        <v-main class="d-flex align-center justify-center">
            <v-container>
                <v-row class="mb-4">
                    <v-col cols="12">
                        <v-table>
                            <thead>
                                <tr>
                                    <th>Username</th>
                                    <th>User Role</th>
                                    <th>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr v-for="user in users" :key="user.id">
                                    <td>{{ user.username }}</td>
                                    <td>{{ user.role }}</td>
                                    <td>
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

import { ref } from 'vue'

const users = ref([
   { id: 1, username: 'alice', role: 'admin' },
   { id: 2, username: 'bob', role: 'user' },
   { id: 3, username: 'carol', role: 'user' }
])

function deleteUser(id: number) {
   users.value = users.value.filter(user => user.id !== id)
}
</script>

<style scoped>
.v-application {
   background: #e3f2fd !important;
}
</style>
