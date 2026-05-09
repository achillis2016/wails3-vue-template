<script setup lang="ts">
import { ref } from 'vue';
import { Dialogs } from '@wailsio/runtime';
import { FileService } from '@bindings/demo01/services/file';

const filePath = ref('');
const content = ref('');
const modified = ref(false);
const loading = ref(false);
const msg = ref('');

const showMsg = (text: string) => {
  msg.value = text;
  setTimeout(() => (msg.value = ''), 3000);
};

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

    loading.value = true;
    content.value = await FileService.Open(path);
    filePath.value = path;
    modified.value = false;
    showMsg(`已打开: ${path}`);
  } catch (err) {
    showMsg(String(err));
  } finally {
    loading.value = false;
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
    showMsg('已保存');
  } catch (err) {
    showMsg(String(err));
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
    showMsg(`已保存: ${path}`);
  } catch (err) {
    showMsg(String(err));
  }
};

const onInput = () => {
  modified.value = true;
};

// Ctrl+S shortcut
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
      <button class="tb-btn" @click="handleOpen">打开</button>
      <button class="tb-btn" :disabled="!modified" @click="handleSave">保存</button>
      <button class="tb-btn" @click="handleSaveAs">另存为</button>
      <span v-if="filePath" class="file-path">{{ filePath }}</span>
      <span v-if="modified" class="dot">●</span>
      <span v-if="msg" class="msg">{{ msg }}</span>
    </div>
    <textarea
      v-if="!loading"
      class="editor-area"
      v-model="content"
      placeholder="打开一个文件开始编辑，或直接输入内容..."
      spellcheck="false"
      @input="onInput"
      @keydown="handleKeydown"
    />
    <div v-else class="loading">加载中...</div>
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
  gap: 0.5rem;
  padding: 0.5rem 0.75rem;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 8px;
  margin-bottom: 0.75rem;
  flex-wrap: wrap;
}

.tb-btn {
  padding: 0.4rem 0.85rem;
  border: 1px solid var(--border);
  border-radius: 5px;
  background: var(--bg-tertiary);
  color: var(--text-primary);
  font-size: 0.82rem;
  cursor: pointer;
  transition: all 0.15s;
}

.tb-btn:hover:not(:disabled) {
  border-color: var(--accent);
  background: var(--bg-hover);
}

.tb-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.file-path {
  flex: 1;
  font-size: 0.78rem;
  color: var(--text-muted);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  margin-left: 0.5rem;
}

.dot {
  color: var(--accent);
  font-size: 0.7rem;
}

.msg {
  font-size: 0.78rem;
  color: var(--accent);
}

.editor-area {
  flex: 1;
  min-height: 400px;
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-secondary);
  color: var(--text-primary);
  font-family: 'Cascadia Code', 'Fira Code', 'Consolas', monospace;
  font-size: 0.88rem;
  line-height: 1.6;
  resize: none;
  outline: none;
  tab-size: 4;
}

.editor-area:focus {
  border-color: var(--accent);
}

.editor-area::placeholder {
  color: var(--text-muted);
}

.loading {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
}
</style>
