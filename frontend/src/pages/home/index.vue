<script setup lang="ts">
import { ref } from 'vue';
import { GreetService } from '@bindings/demo01/services/greet';
import { useCounterStore } from '@/stores/counter';
import {
  ThunderboltOutlined,
  MessageOutlined,
  StarOutlined,
  RocketOutlined,
  CodeOutlined,
  ApiOutlined,
  DatabaseOutlined,
} from '@ant-design/icons-vue';

const counter = useCounterStore();
const name = ref('');
const result = ref('');
const greeting = ref(false);

const doGreet = async () => {
  const n = name.value.trim() || 'anonymous';
  greeting.value = true;
  try {
    result.value = await GreetService.Greet(n);
  } catch (err) {
    console.error(err);
  } finally {
    greeting.value = false;
  }
};

const techStack = [
  { icon: CodeOutlined, label: 'Go 1.25' },
  { icon: RocketOutlined, label: 'Wails v3' },
  { icon: ThunderboltOutlined, label: 'Vue 3' },
  { icon: ApiOutlined, label: 'TypeScript' },
  { icon: ThunderboltOutlined, label: 'Vite' },
  { icon: DatabaseOutlined, label: 'SQLite' },
  { icon: DatabaseOutlined, label: 'GORM' },
  { icon: StarOutlined, label: 'Pinia' },
];
</script>

<template>
  <div class="home">
    <!-- Hero Section -->
    <div class="hero">
      <a-typography-title :level="1" class="hero-title">
        Wails<span class="accent">3</span> + Vue
      </a-typography-title>
      <a-typography-text type="secondary" class="hero-subtitle">
        跨平台桌面应用开发模板
      </a-typography-text>
    </div>

    <!-- Main Cards -->
    <a-row :gutter="[20, 20]" class="mb-6">
      <!-- Greet Card -->
      <a-col :xs="24" :md="12">
        <a-card hoverable class="feature-card">
          <template #cover>
            <div class="card-icon-wrap gradient-blue">
              <MessageOutlined class="card-icon" />
            </div>
          </template>
          <a-card-meta title="Greet 服务" description="演示前后端 Service 绑定通信" />
          <div class="card-content">
            <a-input-search
              v-model:value="name"
              placeholder="输入你的名字..."
              :loading="greeting"
              enter-button="发送"
              size="large"
              @search="doGreet"
            />
            <a-alert
              v-if="result"
              :message="result"
              type="success"
              show-icon
              class="result-alert"
              closable
            />
          </div>
        </a-card>
      </a-col>

      <!-- Counter Card -->
      <a-col :xs="24" :md="12">
        <a-card hoverable class="feature-card">
          <template #cover>
            <div class="card-icon-wrap gradient-purple">
              <StarOutlined class="card-icon" />
            </div>
          </template>
          <a-card-meta title="Pinia 状态管理" description="演示 Vue 状态管理" />
          <div class="card-content counter-content">
            <a-statistic :value="counter.count" :value-style="{ fontSize: '3rem', fontWeight: 700 }">
              <template #prefix>
                <span class="counter-prefix">Count: </span>
              </template>
            </a-statistic>
            <a-space size="large" class="counter-actions">
              <a-button size="large" shape="round" @click="counter.decrement">
                &minus; 减少
              </a-button>
              <a-button type="primary" size="large" shape="round" @click="counter.increment">
                + 增加
              </a-button>
            </a-space>
          </div>
        </a-card>
      </a-col>
    </a-row>

    <!-- Tech Stack -->
    <a-divider>技术栈</a-divider>
    <div class="tech-grid">
      <a-card v-for="tech in techStack" :key="tech.label" :bordered="false" hoverable class="tech-card">
        <div class="tech-card-inner">
          <component :is="tech.icon" class="tech-icon" />
          <span class="tech-label">{{ tech.label }}</span>
        </div>
      </a-card>
    </div>

    <!-- Footer -->
    <div class="footer">
      <a-typography-text type="secondary">
        Made with ❤️ by <strong>achillis</strong>
      </a-typography-text>
    </div>
  </div>
</template>

<style scoped>
.home {
  max-width: 800px;
  margin: 0 auto;
}

/* Hero */
.hero {
  text-align: center;
  margin-bottom: 2.5rem;
}

.hero-title {
  font-size: 2.8rem !important;
  font-weight: 700 !important;
  margin-bottom: 0.5rem !important;
  color: var(--text-primary);
}

.hero .accent {
  color: var(--accent);
}

.hero-subtitle {
  font-size: 1.1rem !important;
}

/* Feature Cards */
.feature-card {
  height: 100%;
}

.card-icon-wrap {
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.gradient-blue {
  background: linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%);
}

.gradient-purple {
  background: linear-gradient(135deg, #8b5cf6 0%, #ec4899 100%);
}

.card-icon {
  font-size: 2rem;
  color: #fff;
}

.feature-card :deep(.ant-card-meta-title) {
  font-size: 1.1rem;
  font-weight: 600;
  color: var(--text-primary);
}

.feature-card :deep(.ant-card-meta-description) {
  font-size: 0.82rem;
  color: var(--text-muted);
}

.card-content {
  padding-top: 1rem;
}

.result-alert {
  margin-top: 0.75rem;
}

/* Counter */
.counter-content {
  text-align: center;
}

.counter-prefix {
  font-size: 0.9rem;
  color: var(--text-muted);
}

.counter-actions {
  margin-top: 1rem;
}

/* Tech Grid */
.tech-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 2rem;
}

@media (max-width: 600px) {
  .tech-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

.tech-card {
  border-radius: 8px;
  border: 1px solid var(--border) !important;
  transition: all 0.2s;
}

.tech-card:hover {
  border-color: var(--accent) !important;
}

.tech-card :deep(.ant-card-body) {
  padding: 12px;
}

.tech-card-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}

.tech-icon {
  font-size: 1.5rem;
  color: var(--accent);
}

.tech-label {
  font-size: 0.82rem;
  font-weight: 500;
  color: var(--text-primary);
}

/* Footer */
.footer {
  text-align: center;
  margin-top: 1rem;
}

.footer strong {
  color: var(--accent);
}

.mb-6 {
  margin-bottom: 1.5rem;
}

:deep(.ant-divider-inner-text) {
  color: var(--text-secondary);
  font-size: 0.9rem;
}
</style>
