<template>
  <v-app>
   <v-main>
      <v-container>
         <v-row class="mb-4">
            <v-col cols="12" class="d-flex justify-end">
               <v-btn color="light-blue lighten-1" @click="showCreateDialog = true">
                  Create New Task
               </v-btn>
            </v-col>
         </v-row>
         <v-row>
            <v-col cols="12">
               <v-table>
                  <thead>
                     <tr>
                        <th>ID</th>
                        <th>Name</th>
                        <th>Description</th>
                        <th>Assignee</th>
                        <th>Assigner</th>
                        <th>Progress</th>
                     </tr>
                  </thead>
                  <tbody>
                     <tr v-for="task in tasks" :key="task.id">
                        <td>{{ task.id }}</td>
                        <td>{{ task.name }}</td>
                        <td>{{ task.description }}</td>
                        <td>{{ task.assignee }}</td>
                        <td>{{ task.assigner }}</td>
                        <td>
                           <v-chip
                              :color="progressColor(task.progress)"
                              text-color="white"
                              small
                           >
                              {{ task.progress }}
                           </v-chip>
                        </td>
                     </tr>
                  </tbody>
               </v-table>
            </v-col>
         </v-row>
         <v-dialog v-model="showCreateDialog" max-width="500">
            <v-card>
               <v-card-title>
                  <span class="text-h6" style="color: #1976d2;">Create New Task</span>
               </v-card-title>
               <v-card-text>
                  <v-form ref="form" v-model="formValid" lazy-validation>
                     <v-text-field
                        v-model="newTask.name"
                        :rules="[v => !!v || 'Task name is required']"
                        label="Task Name"
                        required
                        outlined
                        dense
                        color="light-blue lighten-1"
                     ></v-text-field>
                     <v-text-field
                        v-model="newTask.description"
                        :rules="[v => !!v || 'Description is required']"
                        label="Task Description"
                        required
                        outlined
                        dense
                        color="light-blue lighten-1"
                     ></v-text-field>
                     <v-text-field
                        v-model="newTask.assignee"
                        :rules="[v => !!v || 'Assignee is required']"
                        label="Assignee"
                        required
                        outlined
                        dense
                        color="light-blue lighten-1"
                     ></v-text-field>
                  </v-form>
               </v-card-text>
               <v-card-actions>
                  <v-spacer></v-spacer>
                  <v-btn text @click="showCreateDialog = false">Cancel</v-btn>
                  <v-btn
                     color="light-blue lighten-1"
                     :disabled="!formValid"
                     @click="createTask"
                  >
                     Create
                  </v-btn>
               </v-card-actions>
            </v-card>
         </v-dialog>
      </v-container>
   </v-main>
  </v-app>
</template>

<script setup lang="ts">
definePage({
   meta: {
      requiresRoles: ['admin', 'user']
   },
});

import { ref } from 'vue'

interface Task {
   id: number
   name: string
   description: string
   assignee: string
   assigner: string
   progress: 'approved' | 'in progress' | 'finished'
}

const tasks = ref<Task[]>([
   {
      id: 1,
      name: 'Design Homepage',
      description: 'Create the homepage UI/UX',
      assignee: 'Alice',
      assigner: 'Bob',
      progress: 'in progress'
   },
   {
      id: 2,
      name: 'API Integration',
      description: 'Integrate backend APIs',
      assignee: 'Charlie',
      assigner: 'Alice',
      progress: 'approved'
   },
   {
      id: 3,
      name: 'Write Documentation',
      description: 'Document the project setup',
      assignee: 'Bob',
      assigner: 'Charlie',
      progress: 'finished'
   },
   {
      id: 4,
      name: 'Setup Database',
      description: 'Initialize and seed the database',
      assignee: 'Diana',
      assigner: 'Alice',
      progress: 'in progress'
   },
   {
      id: 5,
      name: 'Testing',
      description: 'Write unit and integration tests',
      assignee: 'Eve',
      assigner: 'Diana',
      progress: 'approved'
   },
   {
      id: 6,
      name: 'Deploy to Production',
      description: 'Deploy the app to production server',
      assignee: 'Frank',
      assigner: 'Eve',
      progress: 'in progress'
   }
])

const showCreateDialog = ref(false)
const formValid = ref(false)
const newTask = ref({
   name: '',
   description: '',
   assignee: ''
})

function createTask() {
   if (formValid.value) {
      const nextId = tasks.value.length > 0 ? Math.max(...tasks.value.map(t => t.id)) + 1 : 1
      tasks.value.push({
         id: nextId,
         name: newTask.value.name,
         description: newTask.value.description,
         assignee: newTask.value.assignee,
         assigner: 'You',
         progress: 'in progress'
      })
      newTask.value.name = ''
      newTask.value.description = ''
      newTask.value.assignee = ''
      showCreateDialog.value = false
      formValid.value = false
   }
}

function progressColor(progress: string) {
   switch (progress) {
      case 'approved':
         return 'green'
      case 'in progress':
         return 'light-blue lighten-1'
      case 'finished':
         return 'grey'
      default:
         return 'primary'
   }
}
</script>

<style scoped>
.v-application {
   background: #e3f2fd !important;
}
</style>
