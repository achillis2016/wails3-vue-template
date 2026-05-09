<script setup lang="ts">
import { ref } from 'vue';
import { useCounterStore } from '@/stores/counter';
import { GreetService } from '@bindings/demo01/services/greet';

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

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Enter') doGreet();
};
</script>

<template>
  <div class="home">
    <section class="hero">
      <h1>Wails<span class="accent">3</span> + Vue</h1>
      <p class="subtitle">跨平台桌面应用开发模板</p>
    </section>

    <div class="grid">
      <div class="card greet-card">
        <div class="card-header">
          <span class="card-icon">&#9993;</span>
          <h3>Greet 服务</h3>
        </div>
        <p class="card-desc">演示前后端 Service 绑定通信</p>
        <div class="input-row">
          <input
            v-model="name"
            class="input"
            placeholder="输入你的名字..."
            @keydown="handleKeydown"
          />
          <button class="btn-primary" :disabled="greeting" @click="doGreet">
            {{ greeting ? '...' : '发送' }}
          </button>
        </div>
        <div v-if="result" class="result">{{ result }}</div>
      </div>

      <div class="card counter-card">
        <div class="card-header">
          <span class="card-icon">&#9733;</span>
          <h3>Pinia 状态</h3>
        </div>
        <p class="card-desc">演示 Pinia 状态管理</p>
        <div class="counter-display">{{ counter.count }}</div>
        <div class="counter-actions">
          <button class="btn-circle" @click="counter.decrement">&minus;</button>
          <button class="btn-circle" @click="counter.increment">+</button>
        </div>
      </div>
    </div>

    <div class="tech-tags">
      <span class="tag">Go 1.25</span>
      <span class="tag">Wails v3</span>
      <span class="tag">Vue 3</span>
      <span class="tag">TypeScript</span>
      <span class="tag">Vite</span>
      <span class="tag">SQLite</span>
      <span class="tag">GORM</span>
      <span class="tag">Pinia</span>
    </div>

    <p class="author">Made by <strong>achillis</strong></p>
  </div>
</template>

<style scoped>
.home {
  max-width: 720px;
  margin: 0 auto;
}

.hero {
  text-align: center;
  margin-bottom: 2rem;
}

.hero h1 {
  font-size: 2.4rem;
  font-weight: 700;
  color: var(--text-primary);
  margin: 0 0 0.3rem;
}

.hero .accent {
  color: var(--accent);
}

.hero .subtitle {
  color: var(--text-muted);
  font-size: 0.95rem;
  margin: 0;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1.25rem;
  margin-bottom: 2rem;
}

@media (max-width: 560px) {
  .grid { grid-template-columns: 1fr; }
}

.card {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 1.5rem;
  transition: background 0.3s, border-color 0.3s;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.4rem;
}

.card-icon { font-size: 1.2rem; }

.card-header h3 {
  font-size: 1rem;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.card-desc {
  font-size: 0.8rem;
  color: var(--text-muted);
  margin: 0 0 1rem;
}

.input-row { display: flex; gap: 0.5rem; }

.input {
  flex: 1;
  height: 36px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-tertiary);
  color: var(--text-primary);
  font-size: 0.85rem;
  outline: none;
  transition: border-color 0.15s;
}

.input:focus { border-color: var(--accent); }

.btn-primary {
  height: 36px;
  padding: 0 16px;
  border: none;
  border-radius: 6px;
  background: var(--accent);
  color: #fff;
  font-size: 0.85rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s;
}

.btn-primary:hover { background: var(--accent-hover); }
.btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }

.result {
  margin-top: 0.75rem;
  padding: 0.5rem 0.75rem;
  background: var(--bg-tertiary);
  border-radius: 6px;
  color: var(--accent);
  font-size: 0.9rem;
  font-weight: 500;
  animation: fadeIn 0.25s ease;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(-4px); }
  to   { opacity: 1; transform: translateY(0); }
}

.counter-display {
  font-size: 3rem;
  font-weight: 700;
  color: var(--text-primary);
  text-align: center;
  font-variant-numeric: tabular-nums;
  margin: 0.25rem 0;
}

.counter-actions {
  display: flex;
  justify-content: center;
  gap: 1rem;
}

.btn-circle {
  width: 36px;
  height: 36px;
  border: 1px solid var(--border);
  border-radius: 50%;
  background: var(--bg-tertiary);
  color: var(--text-primary);
  font-size: 1.1rem;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
}

.btn-circle:hover {
  border-color: var(--accent);
  background: var(--bg-hover);
}

.tech-tags {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.5rem;
}

.tag {
  padding: 0.3rem 0.75rem;
  border-radius: 20px;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 0.78rem;
  font-weight: 500;
}

.author {
  text-align: center;
  color: var(--text-muted);
  font-size: 0.78rem;
  margin-top: 1.5rem;
}

.author strong {
  color: var(--accent);
}
</style>
