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
    <p class="desc">Wails3 + Vue 3 + TypeScript 桌面应用模板</p>

    <div class="author-card">
      <div class="avatar">A</div>
      <h3>Author: achillis</h3>
      <div class="links">
        <a href="https://github.com/achillis2016" target="_blank" class="link github">
          <span class="icon">&#9758;</span> GitHub
        </a>
        <a href="https://gitee.com/achillis" target="_blank" class="link gitee">
          <span class="icon">&#9758;</span> Gitee
        </a>
      </div>
    </div>

    <p class="time">当前时间：{{ time }}</p>
  </div>
</template>

<style scoped>
.about {
  max-width: 480px;
  margin: 0 auto;
  text-align: center;
}

h2 {
  font-size: 1.5rem;
  margin-bottom: 0.25rem;
}

.desc {
  color: var(--text-muted);
  font-size: 0.9rem;
  margin-bottom: 2rem;
}

.author-card {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 2rem;
  margin-bottom: 1.5rem;
  transition: background 0.3s, border-color 0.3s;
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: var(--accent);
  color: #fff;
  font-size: 1.5rem;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 0.75rem;
}

.author-card h3 {
  font-size: 1.1rem;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 1rem;
}

.links {
  display: flex;
  justify-content: center;
  gap: 1rem;
}

.link {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.5rem 1rem;
  border-radius: 6px;
  font-size: 0.85rem;
  font-weight: 500;
  text-decoration: none;
  transition: all 0.15s;
}

.icon { font-size: 1rem; }

.github {
  background: #24292e;
  color: #fff;
}

.github:hover { background: #1b1f23; }

.gitee {
  background: #c71d23;
  color: #fff;
}

.gitee:hover { background: #a5191e; }

.time {
  color: var(--text-muted);
  font-size: 0.85rem;
}
</style>
