<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { Events } from '@wailsio/runtime';
import { GithubOutlined } from '@ant-design/icons-vue';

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

    <a-card :bordered="false" class="author-card">
      <div class="card-inner">
        <a-avatar :size="56" style="background: var(--accent); font-size: 1.5rem; font-weight: 700">A</a-avatar>
        <h3>Author: achillis</h3>
        <a-space>
          <a-button href="https://github.com/achillis2016" target="_blank" type="primary" ghost>
            <template #icon><GithubOutlined /></template>
            GitHub
          </a-button>
          <a-button href="https://gitee.com/achillis" target="_blank" danger>
            <template #icon><GithubOutlined /></template>
            Gitee
          </a-button>
        </a-space>
      </div>
    </a-card>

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
  margin-bottom: 1.5rem;
  transition: background 0.3s, border-color 0.3s;
}

.card-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  padding: 1rem 0;
}

.author-card :deep(.ant-card-body) {
  padding: 1.5rem;
}

.author-card h3 {
  font-size: 1.1rem;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.time {
  color: var(--text-muted);
  font-size: 0.85rem;
}
</style>
