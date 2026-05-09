<script setup lang="ts">
import { ref } from 'vue';
import { useCounterStore } from '../../stores/counter';
import { GreetService } from '../../../bindings/demo01/services/greet';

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
  </div>
</template>

<style scoped>
.home {
  max-width: 720px;
  margin: 0 auto;
}

/* ── Hero ── */
.hero {
  text-align: center;
  margin-bottom: 2rem;
}

.hero h1 {
  font-size: 2.4rem;
  font-weight: 700;
  color: #fff;
  margin: 0 0 0.3rem;
}

.hero .accent {
  color: #3b82f6;
}

.hero .subtitle {
  color: #6b7b8d;
  font-size: 0.95rem;
  margin: 0;
}

/* ── Grid ── */
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1.25rem;
  margin-bottom: 2rem;
}

@media (max-width: 560px) {
  .grid {
    grid-template-columns: 1fr;
  }
}

/* ── Card ── */
.card {
  background: #15202b;
  border: 1px solid #2d3a4a;
  border-radius: 10px;
  padding: 1.5rem;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.4rem;
}

.card-icon {
  font-size: 1.2rem;
}

.card-header h3 {
  font-size: 1rem;
  font-weight: 600;
  color: #e2e8f0;
  margin: 0;
}

.card-desc {
  font-size: 0.8rem;
  color: #5a6a7a;
  margin: 0 0 1rem;
}

/* ── Greet card ── */
.input-row {
  display: flex;
  gap: 0.5rem;
}

.input {
  flex: 1;
  height: 36px;
  padding: 0 12px;
  border: 1px solid #2d3a4a;
  border-radius: 6px;
  background: #0d1520;
  color: #e2e8f0;
  font-size: 0.85rem;
  outline: none;
  transition: border-color 0.15s;
}

.input:focus {
  border-color: #3b82f6;
}

.btn-primary {
  height: 36px;
  padding: 0 16px;
  border: none;
  border-radius: 6px;
  background: #3b82f6;
  color: #fff;
  font-size: 0.85rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s;
}

.btn-primary:hover {
  background: #2563eb;
}

.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.result {
  margin-top: 0.75rem;
  padding: 0.5rem 0.75rem;
  background: #0d1520;
  border-radius: 6px;
  color: #64b5f6;
  font-size: 0.9rem;
  font-weight: 500;
  animation: fadeIn 0.25s ease;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(-4px); }
  to   { opacity: 1; transform: translateY(0); }
}

/* ── Counter card ── */
.counter-display {
  font-size: 3rem;
  font-weight: 700;
  color: #f1f5f9;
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
  border: 1px solid #2d3a4a;
  border-radius: 50%;
  background: #0d1520;
  color: #e2e8f0;
  font-size: 1.1rem;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
}

.btn-circle:hover {
  border-color: #3b82f6;
  background: #1a2535;
}

/* ── Tech tags ── */
.tech-tags {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.5rem;
}

.tag {
  padding: 0.3rem 0.75rem;
  border-radius: 20px;
  background: #15202b;
  border: 1px solid #2d3a4a;
  color: #8899aa;
  font-size: 0.78rem;
  font-weight: 500;
}
</style>
