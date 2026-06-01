<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { todoApi } from '@/api';
import type { Todo } from '@bindings/demo01/model';
import { DeleteOutlined, EditOutlined } from '@ant-design/icons-vue';

const dataSource = ref<Todo[]>([]);
const loading = ref(false);
const newTodo = ref('');

const columns = [
  {
    title: '状态',
    key: 'done',
    width: 80,
    align: 'center' as const,
  },
  {
    title: '待办事项',
    dataIndex: 'title',
    key: 'title',
  },
  {
    title: '创建时间',
    dataIndex: 'createdAt',
    key: 'createdAt',
    width: 180,
    customRender: ({ text }: { text: string }) => {
      return new Date(text).toLocaleString('zh-CN');
    },
  },
  {
    title: '操作',
    key: 'action',
    width: 100,
    align: 'center' as const,
  },
];

const fetchList = async () => {
  loading.value = true;
  try {
    dataSource.value = await todoApi.list();
  } catch (err) {
    console.error('fetch todo failed:', err);
  } finally {
    loading.value = false;
  }
};

const addTodo = async () => {
  const title = newTodo.value.trim();
  if (!title) return;
  try {
    await todoApi.add(title);
    newTodo.value = '';
    await fetchList();
  } catch (err) {
    console.error('add todo failed:', err);
  }
};

const toggleTodo = async (record: Todo) => {
  try {
    await todoApi.toggle(record.id);
    await fetchList();
  } catch (err) {
    console.error('toggle todo failed:', err);
  }
};

const deleteTodo = async (id: number) => {
  try {
    await todoApi.delete(id);
    await fetchList();
  } catch (err) {
    console.error('delete todo failed:', err);
  }
};

onMounted(fetchList);
</script>

<template>
  <div class="todo-page">
    <div class="todo-header">
      <div>
        <h2>Todo List</h2>
        <p class="subtitle">SQLite + GORM demo</p>
      </div>
      <a-input-search
        v-model:value="newTodo"
        placeholder="输入待办事项..."
        enter-button="添加"
        size="large"
        style="width: 320px"
        @search="addTodo"
      />
    </div>

    <a-table
      :columns="columns"
      :data-source="dataSource"
      :loading="loading"
      :pagination="{ pageSize: 10, showSizeChanger: false }"
      row-key="id"
      size="middle"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'done'">
          <a-tag :color="(record as Todo).done ? 'green' : 'default'">
            {{ (record as Todo).done ? '已完成' : '待完成' }}
          </a-tag>
        </template>
        <template v-if="column.key === 'title'">
          <span :class="{ 'line-through': (record as Todo).done }">
            {{ (record as Todo).title }}
          </span>
        </template>
        <template v-if="column.key === 'action'">
          <a-space>
            <a-button type="text" size="small" @click="toggleTodo(record as Todo)">
              <template #icon>
                <EditOutlined />
              </template>
              {{ (record as Todo).done ? '撤销' : '完成' }}
            </a-button>
            <a-popconfirm title="确定删除这条待办吗？" @confirm="deleteTodo((record as Todo).id)">
              <a-button type="text" danger size="small">
                <template #icon>
                  <DeleteOutlined />
                </template>
              </a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </template>
    </a-table>
  </div>
</template>

<style scoped>
.todo-page {
  max-width: 800px;
  margin: 0 auto;
}

.todo-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1.5rem;
  gap: 1rem;
  flex-wrap: wrap;
}

h2 {
  font-size: 1.5rem;
  margin: 0 0 0.25rem;
}

.subtitle {
  color: var(--text-muted);
  font-size: 0.85rem;
  margin: 0;
}

.line-through {
  text-decoration: line-through;
  color: var(--text-muted);
}

:deep(.ant-table) {
  background: var(--bg-secondary);
}

:deep(.ant-table-thead > tr > th) {
  background: var(--bg-tertiary) !important;
  color: var(--text-primary);
  border-bottom: 1px solid var(--border);
}

:deep(.ant-table-tbody > tr > td) {
  border-bottom: 1px solid var(--border);
}

:deep(.ant-table-tbody > tr:hover > td) {
  background: var(--bg-hover) !important;
}

:deep(.ant-table-empty .ant-table-cell) {
  color: var(--text-muted);
}
</style>
