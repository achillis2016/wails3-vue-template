<script setup lang="ts">
import { ref } from 'vue';
import { message } from 'ant-design-vue';
import { Dialogs } from '@wailsio/runtime';
import { FileService } from '@bindings/demo01/services/file';
import { FolderOpenOutlined, SaveOutlined, SaveOutlined as SaveAsIcon } from '@ant-design/icons-vue';

const filePath = ref('');
const content = ref('');
const modified = ref(false);
const editorLoading = ref(false);

const handleOpen = async () => {
  try {
    const path = (await Dialogs.OpenFile({
      Title: '打开文件',
      Filters: [
        { DisplayName: '文本文件', Pattern: '*.txt;*.md;*.json;*.xml;*.html;*.css;*.js;*.ts;*.go;*.yml;*.yaml' },
        { DisplayName: '所有文件', Pattern: '*.*' },
      ],
    })) as string;
    if (!path) return;

    editorLoading.value = true;
    content.value = await FileService.Open(path);
    filePath.value = path;
    modified.value = false;
    message.success(`已打开: ${path}`);
  } catch (err) {
    message.error(String(err));
  } finally {
    editorLoading.value = false;
  }
};

const handleSave = async () => {
  try {
    if (!filePath.value) {
      await handleSaveAs();
      return;
    }
    await FileService.Save(filePath.value, content.value);
    modified.value = false;
    message.success('已保存');
  } catch (err) {
    message.error(String(err));
  }
};

const handleSaveAs = async () => {
  try {
    const path = (await Dialogs.SaveFile({
      Title: '另存为',
      Filename: filePath.value || 'untitled.txt',
      Filters: [
        { DisplayName: '文本文件', Pattern: '*.txt;*.md' },
        { DisplayName: '所有文件', Pattern: '*.*' },
      ],
    })) as string;
    if (!path) return;

    await FileService.Save(path, content.value);
    filePath.value = path;
    modified.value = false;
    message.success(`已保存: ${path}`);
  } catch (err) {
    message.error(String(err));
  }
};

const onInput = () => {
  modified.value = true;
};

const handleKeydown = (e: KeyboardEvent) => {
  if ((e.ctrlKey || e.metaKey) && e.key === 's') {
    e.preventDefault();
    handleSave();
  }
};
</script>

<template>
  <div class="editor">
    <div class="toolbar">
      <a-space>
        <a-button @click="handleOpen">
          <template #icon><FolderOpenOutlined /></template>
          打开
        </a-button>
        <a-button :disabled="!modified" @click="handleSave">
          <template #icon><SaveOutlined /></template>
          保存
        </a-button>
        <a-button @click="handleSaveAs">
          <template #icon><SaveAsIcon /></template>
          另存为
        </a-button>
      </a-space>
      <a-breadcrumb v-if="filePath" class="file-path">
        <a-breadcrumb-item>{{ filePath }}</a-breadcrumb-item>
      </a-breadcrumb>
      <a-tag v-if="modified" color="blue">已修改</a-tag>
    </div>

    <a-spin :spinning="editorLoading">
      <a-textarea
        v-if="!editorLoading"
        v-model:value="content"
        placeholder="打开一个文件开始编辑，或直接输入内容..."
        :auto-size="{ minRows: 18 }"
        spellcheck="false"
        class="editor-area"
        @input="onInput"
        @keydown="handleKeydown"
      />
    </a-spin>
  </div>
</template>

<style scoped>
.editor {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 8px;
  margin-bottom: 0.75rem;
  flex-wrap: wrap;
}

.file-path {
  flex: 1;
  overflow: hidden;
}

.file-path :deep(.ant-breadcrumb) {
  font-size: 0.82rem;
  color: var(--text-muted);
}

.editor-area {
  font-family: 'Cascadia Code', 'Fira Code', 'Consolas', monospace;
  font-size: 0.88rem;
  line-height: 1.6;
  tab-size: 4;
}

.editor-area :deep(.ant-input) {
  background: var(--bg-secondary);
  color: var(--text-primary);
  border-radius: 8px;
}

.editor-area :deep(textarea) {
  font-family: 'Cascadia Code', 'Fira Code', 'Consolas', monospace;
  font-size: 0.88rem;
  line-height: 1.6;
  tab-size: 4;
  color: var(--text-primary);
  background: var(--bg-secondary);
}

.editor-area :deep(textarea::placeholder) {
  color: var(--text-muted);
}
</style>
