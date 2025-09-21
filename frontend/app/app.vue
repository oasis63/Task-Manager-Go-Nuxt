<!-- <template>
  <div>
    <NuxtRouteAnnouncer />
    <NuxtWelcome />
  </div>
</template> -->

<template>
  <div class="p-6">
    <h1 class="text-2xl font-bold">Task Manager</h1>

    <div class="mt-4">
      <input
        v-model="newTask"
        placeholder="New task..."
        class="border p-2 rounded"
      />
      <button
        @click="addTask"
        class="ml-2 px-4 py-2 bg-blue-500 text-white rounded"
      >
        Add
      </button>
    </div>

    <ul class="mt-4 space-y-2">
      <li v-for="task in tasks" :key="task.id" class="flex items-center">
        <input
          type="checkbox"
          v-model="task.completed"
          @change="toggleTask(task)"
        />
        <span :class="{ 'line-through': task.completed }" class="ml-2">{{
          task.title
        }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import { BACKEND_URL } from "./utils/contants";

const tasks = ref([]);
const newTask = ref("");

async function fetchTasks() {
  const res = await fetch(`${BACKEND_URL}/tasks`);
  tasks.value = await res.json();

  console.log("tasks : ", tasks);
}

async function addTask() {
  if (!newTask.value) return;
  const res = await fetch(`${BACKEND_URL}/tasks`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title: newTask.value, completed: false }),
  });
  const task = await res.json();
  tasks.value.push(task);
  newTask.value = "";
}

function toggleTask(task) {
  fetch(`${BACKEND_URL}/tasks/${task.id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ completed: task.completed }),
  });
}

onMounted(fetchTasks);
</script>

<style>
.line-through {
  text-decoration: line-through;
}
</style>
