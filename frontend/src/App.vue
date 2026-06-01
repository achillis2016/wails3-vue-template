<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { Events } from '@wailsio/runtime';
import { useThemeStore } from './stores/theme';

const theme = useThemeStore();
const showCloseDialog = ref(false);

onMounted(() => {
  Events.On('confirm-close', () => {
    showCloseDialog.value = true;
  });
});

const handleConfirmClose = () => {
  Events.Emit('close-confirmed', '');
};

const handleCancelClose = () => {
  showCloseDialog.value = false;
};
</script>

<template>
  <div class="layout">
    <aside class="sidebar">
      <div class="logo-area">
        <img src="/wails.png" class="logo" alt="Wails logo" />
        <span class="app-name">demo01</span>
        <button class="theme-btn" :title="theme.isDark ? '切换日间模式' : '切换夜间模式'" @click="theme.toggle">
          {{ theme.isDark ? '☀️' : '🌙' }}
        </button>
      </div>
      <nav class="nav">
        <router-link to="/">Home</router-link>
        <router-link to="/todo">Todo</router-link>
        <router-link to="/edit">Edit</router-link>
        <router-link to="/about">About</router-link>
        <router-link to="/notify">Notify</router-link>
      </nav>
    </aside>
    <main class="main">
      <router-view />
    </main>

    <!-- 关闭确认对话框 -->
    <Teleport to="body">
      <div v-if="showCloseDialog" class="overlay" @click.self="handleCancelClose">
        <div class="dialog">
          <p class="dialog-msg">确定要退出程序吗？</p>
          <div class="dialog-actions">
            <button class="btn-cancel" @click="handleCancelClose">取消</button>
            <button class="btn-confirm" @click="handleConfirmClose">确定</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family:
    'Inter',
    -apple-system,
    BlinkMacSystemFont,
    sans-serif;
  background-color: var(--bg-primary);
  color: var(--text-primary);
  transition: background-color 0.3s, color 0.3s;
}

.layout {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  width: 200px;
  min-width: 200px;
  background-color: var(--bg-secondary);
  padding: 1.5rem 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border);
  transition: background-color 0.3s, border-color 0.3s;
}

.logo-area {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0 1rem 1.25rem;
  border-bottom: 1px solid var(--border);
  margin-bottom: 1rem;
  transition: border-color 0.3s;
}

.logo {
  width: 28px;
  height: 28px;
}

.app-name {
  font-size: 1.1rem;
  font-weight: 600;
  flex: 1;
}

.theme-btn {
  width: 32px;
  height: 32px;
  border: 1px solid var(--border);
  border-radius: 50%;
  background: transparent;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.85rem;
  transition: border-color 0.3s;
}

.theme-btn:hover {
  border-color: var(--accent);
}

.nav {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  padding: 0 0.75rem;
}

.nav a {
  display: block;
  padding: 0.6rem 0.75rem;
  color: var(--text-secondary);
  text-decoration: none;
  border-radius: 6px;
  font-size: 0.9rem;
  transition: all 0.15s;
}

.nav a:hover {
  background-color: var(--bg-hover);
  color: var(--text-primary);
}

.nav a.router-link-exact-active {
  background-color: var(--accent-light);
  color: var(--accent);
}

.main {
  flex: 1;
  overflow-y: auto;
  padding: 2rem;
}

/* ── Close confirm dialog ── */
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.dialog {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 1.5rem 2rem;
  min-width: 300px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
}

.dialog-msg {
  font-size: 0.95rem;
  color: var(--text-primary);
  margin: 0 0 1.25rem;
  text-align: center;
}

.dialog-actions {
  display: flex;
  justify-content: center;
  gap: 0.75rem;
}

.btn-cancel,
.btn-confirm {
  padding: 0.5rem 1.5rem;
  border: none;
  border-radius: 6px;
  font-size: 0.85rem;
  cursor: pointer;
  transition: background 0.15s;
}

.btn-cancel {
  background: var(--bg-tertiary);
  color: var(--text-secondary);
  border: 1px solid var(--border);
}

.btn-cancel:hover {
  background: var(--bg-hover);
}

.btn-confirm {
  background: var(--accent);
  color: #fff;
}

.btn-confirm:hover {
  background: var(--accent-hover);
}
</style>
