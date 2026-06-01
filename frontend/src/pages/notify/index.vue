<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { Events } from '@wailsio/runtime';
import { NotificationService } from '@bindings/demo01/services/notification';

interface NotificationResponse {
  id: string;
  actionIdentifier: string;
  userText: string;
}

const lastResponse = ref<NotificationResponse | null>(null);

onMounted(() => {
  Events.On('notification-clicked', (event: any) => {
    lastResponse.value = {
      ...event.data,
    };
  });
});

const sendBasic = async () => {
  try {
    await NotificationService.SendBasic('你好 Wails!', '这是一条最基础的原生系统通知');
  } catch (err) {
    console.error('[notify] sendBasic failed:', err);
  }
};

const sendWithSubtitle = async () => {
  try {
    await NotificationService.SendWithSubtitle(
      '项目进度更新',
      '后端重构模块',
      '目前进度已达到 85%，预计明日完成交付。'
    );
  } catch (err) {
    console.error('[notify] sendWithSubtitle failed:', err);
  }
};

const sendInteractive = async () => {
  try {
    await NotificationService.SendInteractive('审批申请', '来自「系统管理员」的待办事项提醒，请查收。');
  } catch (err) {
    console.error('[notify] sendInteractive failed:', err);
  }
};
</script>

<template>
  <div class="notify-page">
    <h2 class="page-title">原生系统通知</h2>
    <p class="page-desc">Wails 提供了跨系统的原生通知支持，包括基础通知和带有操作按钮、文本回复的交互式通知。</p>

    <div class="cards">
      <!-- 基础通知 -->
      <div class="card">
        <div class="card-header">
          <span class="card-icon">&#x1F514;</span>
          <span class="card-title">发送基础通知</span>
        </div>
        <p class="card-desc">最简单的跨平台即时提醒。</p>
        <button class="btn btn-primary" @click="sendBasic">发送基础通知</button>
      </div>

      <!-- 带副标题通知 -->
      <div class="card">
        <div class="card-header">
          <span class="card-icon">&#x1F4CB;</span>
          <span class="card-title">发送带副标题通知</span>
        </div>
        <p class="card-desc">支持副标题的层次化信息展示。</p>
        <button class="btn btn-primary" @click="sendWithSubtitle">发送带副标题通知</button>
      </div>

      <!-- 交互式通知 -->
      <div class="card card-wide">
        <div class="card-header">
          <span class="card-icon">&#x1F4AC;</span>
          <span class="card-title">发送交互式通知</span>
        </div>
        <p class="card-desc">带有操作按钮（通过/驳回）和文本回复框的通知。</p>
        <div class="interactive-preview">
          <div class="preview-icon">&#x1F4E8;</div>
          <div class="preview-content">
            <div class="preview-title">审批申请</div>
            <div class="preview-body">来自「系统管理员」的待办事项提醒，请查收。</div>
          </div>
        </div>
        <div class="preview-actions">
          <span class="action-tag action-approve">通过</span>
          <span class="action-tag action-reject">驳回</span>
          <span class="action-tag action-reply">回复...</span>
        </div>
        <button class="btn btn-primary btn-lg" @click="sendInteractive">发送交互式通知</button>
      </div>
    </div>

    <!-- 交互响应展示区 -->
    <div class="response-section">
      <h3 class="response-title">最后一次交互响应</h3>
      <div class="response-card">
        <template v-if="lastResponse">
          <div class="response-header">
            <span class="response-action">Action: {{ lastResponse.actionIdentifier }}</span>
          </div>
          <div class="response-grid">
            <div class="response-label">Notification ID</div>
            <div class="response-value font-mono">{{ lastResponse.id }}</div>
            <div class="response-label">User Text</div>
            <div class="response-value text-accent">
              {{ lastResponse.userText || '(None)' }}
            </div>
          </div>
        </template>
        <div v-else class="response-empty">
          <span class="empty-icon">&#x1F4AC;</span>
          <p>尚未收到交互响应</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.notify-page {
  max-width: 720px;
}

.page-title {
  font-size: 1.5rem;
  font-weight: 600;
  margin: 0 0 0.5rem;
}

.page-desc {
  font-size: 0.9rem;
  color: var(--text-secondary);
  margin: 0 0 1.5rem;
}

.cards {
  display: grid;
  gap: 1rem;
  margin-bottom: 2rem;
}

.card {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 1.25rem;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
}

.card-icon {
  font-size: 1.2rem;
}

.card-title {
  font-size: 1rem;
  font-weight: 600;
}

.card-desc {
  font-size: 0.85rem;
  color: var(--text-secondary);
  margin: 0 0 1rem;
}

.btn {
  padding: 0.6rem 1.2rem;
  border: none;
  border-radius: 6px;
  font-size: 0.9rem;
  cursor: pointer;
  transition: background 0.15s;
}

.btn-primary {
  background: var(--accent);
  color: #fff;
}

.btn-primary:hover {
  background: var(--accent-hover, #4a8fe7);
}

.btn-lg {
  width: 100%;
  padding: 0.75rem;
  font-size: 0.95rem;
}

.interactive-preview {
  display: flex;
  gap: 0.75rem;
  align-items: flex-start;
  background: var(--bg-tertiary);
  border-radius: 8px;
  padding: 0.75rem;
  margin-bottom: 0.75rem;
}

.preview-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.preview-content {
  flex: 1;
  min-width: 0;
}

.preview-title {
  font-size: 0.9rem;
  font-weight: 600;
  margin-bottom: 0.25rem;
}

.preview-body {
  font-size: 0.8rem;
  color: var(--text-secondary);
}

.preview-actions {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 0.75rem;
}

.action-tag {
  padding: 0.25rem 0.75rem;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 500;
}

.action-approve {
  border: 1px solid var(--accent);
  color: var(--accent);
}

.action-reject {
  border: 1px solid var(--border);
  color: var(--text-secondary);
}

.action-reply {
  color: var(--text-placeholder);
  font-style: italic;
}

/* Response section */
.response-section {
  margin-top: 1.5rem;
}

.response-title {
  font-size: 1rem;
  font-weight: 600;
  margin: 0 0 0.75rem;
}

.response-card {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 1.25rem;
  min-height: 100px;
}

.response-header {
  display: flex;
  justify-content: space-between;
  border-bottom: 1px solid var(--border);
  padding-bottom: 0.5rem;
  margin-bottom: 0.75rem;
}

.response-action {
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--accent);
}

.response-grid {
  display: grid;
  grid-template-columns: 140px 1fr;
  gap: 0.5rem;
  font-size: 0.85rem;
}

.response-label {
  color: var(--text-secondary);
}

.response-value {
  font-weight: 500;
}

.font-mono {
  font-family: 'Courier New', monospace;
}

.text-accent {
  color: var(--accent);
}

.response-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 1.5rem;
  color: var(--text-placeholder);
}

.empty-icon {
  font-size: 2rem;
  opacity: 0.3;
  margin-bottom: 0.5rem;
}

.response-empty p {
  font-size: 0.85rem;
  margin: 0;
}
</style>
