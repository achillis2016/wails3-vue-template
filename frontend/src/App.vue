<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { Events } from '@wailsio/runtime';
import { ExclamationCircleOutlined } from '@ant-design/icons-vue';
import { useThemeStore } from './stores/theme';
import zhCN from 'ant-design-vue/es/locale/zh_CN';

const theme = useThemeStore();
const router = useRouter();
const menuKey = computed(() => router.currentRoute.value.path);

// 关闭确认
const showCloseDialog = ref(false);

onMounted(() => {
  Events.On('confirm-close', () => {
    showCloseDialog.value = true;
  });
});

const handleConfirmClose = () => {
  showCloseDialog.value = false;
  Events.Emit('close-confirmed', '');
};

const handleCancelClose = () => {
  showCloseDialog.value = false;
};
</script>

<template>
  <a-config-provider :locale="zhCN" :theme="{ token: { colorBgContainer: 'var(--bg-secondary)', colorText: 'var(--text-primary)', colorBorder: 'var(--border)', colorPrimary: '#3b82f6' } }">
    <a-layout class="layout">
      <a-layout-sider :width="200" :theme="theme.isDark ? 'dark' : 'light'" class="sidebar">
        <div class="logo-area">
          <img src="/wails.png" class="logo" alt="Wails logo" />
          <span class="app-name">demo01</span>
          <a-tooltip :title="theme.isDark ? '切换日间模式' : '切换夜间模式'">
            <a-button type="text" size="small" class="theme-btn" @click="theme.toggle">
              {{ theme.isDark ? '☀️' : '🌙' }}
            </a-button>
          </a-tooltip>
        </div>
        <a-menu v-model:selectedKeys="menuKey" mode="inline" class="nav">
          <a-menu-item key="/">
            <router-link to="/">Home</router-link>
          </a-menu-item>
          <a-menu-item key="/todo">
            <router-link to="/todo">Todo</router-link>
          </a-menu-item>
          <a-menu-item key="/edit">
            <router-link to="/edit">Edit</router-link>
          </a-menu-item>
          <a-menu-item key="/notify">
            <router-link to="/notify">Notify</router-link>
          </a-menu-item>
          <a-menu-item key="/about">
            <router-link to="/about">About</router-link>
          </a-menu-item>
        </a-menu>
      </a-layout-sider>

      <a-layout-content class="main">
        <router-view />
      </a-layout-content>
    </a-layout>

    <!-- 关闭确认对话框 -->
    <a-modal
      v-model:open="showCloseDialog"
      title="退出确认"
      ok-text="确定"
      cancel-text="取消"
      @ok="handleConfirmClose"
      @cancel="handleCancelClose"
    >
      <div class="flex items-center gap-2">
        <ExclamationCircleOutlined style="color: #faad14; font-size: 22px" />
        <span>确定要退出程序吗？</span>
      </div>
    </a-modal>
  </a-config-provider>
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
  background-color: var(--bg-secondary) !important;
  border-right: 1px solid var(--border);
}

.sidebar .ant-layout-sider-children {
  background-color: var(--bg-secondary) !important;
}

.logo-area {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 1rem 1rem 0.75rem;
  border-bottom: 1px solid var(--border);
  margin-bottom: 0.5rem;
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
  font-size: 0.85rem;
}

.nav .ant-menu-item {
  margin: 2px 8px;
  border-radius: 6px;
}

.nav .ant-menu-item a {
  color: var(--text-secondary);
  font-size: 0.9rem;
}

.nav .ant-menu-item-selected {
  background-color: var(--accent-light) !important;
}

.nav .ant-menu-item-selected a {
  color: var(--accent) !important;
}

.nav .ant-menu-item:hover {
  background-color: var(--bg-hover) !important;
}

.main {
  flex: 1;
  overflow-y: auto;
  padding: 2rem;
  background-color: var(--bg-primary) !important;
}
</style>
