<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { Events } from '@wailsio/runtime';
import { NotificationService } from '@bindings/demo01/services/notification';
import { BellOutlined, FileOutlined, MessageOutlined } from '@ant-design/icons-vue';

interface NotificationResponse {
  id: string;
  actionIdentifier: string;
  userText: string;
}

const lastResponse = ref<NotificationResponse | null>(null);

onMounted(() => {
  Events.On('notification-clicked', (event: any) => {
    lastResponse.value = { ...event.data };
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

    <a-row :gutter="16">
      <a-col :span="12">
        <a-card title="发送基础通知" :bordered="false" class="h-full">
          <template #extra><BellOutlined /></template>
          <p class="card-desc">最简单的跨平台即时提醒。</p>
          <a-button type="primary" block @click="sendBasic">发送基础通知</a-button>
        </a-card>
      </a-col>
      <a-col :span="12">
        <a-card title="发送带副标题通知" :bordered="false" class="h-full">
          <template #extra><FileOutlined /></template>
          <p class="card-desc">支持副标题的层次化信息展示。</p>
          <a-button type="primary" block @click="sendWithSubtitle">发送带副标题通知</a-button>
        </a-card>
      </a-col>
      <a-col :span="24">
        <a-card title="发送交互式通知" :bordered="false">
          <template #extra><MessageOutlined /></template>
          <p class="card-desc">带有操作按钮（通过/驳回）和文本回复框的通知。</p>

          <a-alert message="审批申请" description="来自「系统管理员」的待办事项提醒，请查收。" type="info" show-icon class="mb-3" />

          <div class="mb-3">
            <a-tag color="success">通过</a-tag>
            <a-tag>驳回</a-tag>
            <a-tag color="default">回复...</a-tag>
          </div>

          <a-button type="primary" block size="large" @click="sendInteractive">
            <template #icon><MessageOutlined /></template>
            发送交互式通知
          </a-button>
        </a-card>
      </a-col>
    </a-row>

    <!-- 交互响应 -->
    <div class="response-section">
      <h3 class="response-title">最后一次交互响应</h3>
      <a-card :bordered="false" class="response-card">
        <template v-if="lastResponse">
          <a-descriptions size="small" :column="1">
            <a-descriptions-item label="Action">
              <a-tag color="blue">{{ lastResponse.actionIdentifier }}</a-tag>
            </a-descriptions-item>
            <a-descriptions-item label="Notification ID">
              <span class="font-mono">{{ lastResponse.id }}</span>
            </a-descriptions-item>
            <a-descriptions-item label="User Text">
              <span class="text-accent">{{ lastResponse.userText || '(None)' }}</span>
            </a-descriptions-item>
          </a-descriptions>
        </template>
        <a-empty v-else description="尚未收到交互响应" :image="false" />
      </a-card>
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

.card-desc {
  font-size: 0.8rem;
  color: var(--text-muted);
  margin-bottom: 1rem;
}

.mb-3 {
  margin-bottom: 0.75rem;
}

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
  min-height: 100px;
}

.font-mono {
  font-family: 'Courier New', monospace;
}

.text-accent {
  color: var(--accent);
}

:deep(.ant-card-head) {
  border-bottom: none;
  padding: 0;
  min-height: auto;
}

:deep(.ant-card-head-title) {
  color: var(--text-primary);
  font-weight: 600;
}

:deep(.ant-card-body) {
  padding: 0.75rem 0 1.5rem;
}

:deep(.ant-empty) {
  padding: 1rem 0;
}

:deep(.ant-descriptions-item-label) {
  color: var(--text-secondary);
}
</style>
