<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { Events } from '@wailsio/runtime';

const time = ref('');

onMounted(() => {
  Events.On('time', (timeValue: { data: string }) => {
    time.value = timeValue.data;
  });
});
</script>

<template>
  <div class="about">
    <h2>About</h2>
    <p>Wails3 + Vue 3 + TypeScript 桌面应用模板</p>
    <p class="time">当前时间：{{ time }}</p>
    <router-link to="/">返回首页</router-link>
  </div>
</template>

<style scoped>
.about {
  text-align: center;
  margin-top: 2rem;
}
.time {
  color: #888;
  font-size: 0.9rem;
}
.about a {
  color: #646cff;
}
</style>
