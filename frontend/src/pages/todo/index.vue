<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { TodoService } from '../../../bindings/demo01/services/todo';

interface Todo {
  id: number;
  title: string;
  done: boolean;
  createdAt: string;
  updatedAt: string;
}

const todos = ref<Todo[]>([]);
const newTitle = ref('');
const loading = ref(false);

const fetchList = async () => {
  loading.value = true;
  try {
    todos.value = (await TodoService.List()) as Todo[];
  } catch (err) {
    console.error(err);
  } finally {
    loading.value = false;
  }
};

const addTodo = async () => {
  const title = newTitle.value.trim();
  if (!title) return;
  try {
    await TodoService.Add(title);
    newTitle.value = '';
    await fetchList();
  } catch (err) {
    console.error(err);
  }
};

const toggleTodo = async (id: number) => {
  try {
    await TodoService.Toggle(id);
    await fetchList();
  } catch (err) {
    console.error(err);
  }
};

const deleteTodo = async (id: number) => {
  try {
    await TodoService.Delete(id);
    await fetchList();
  } catch (err) {
    console.error(err);
  }
};

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Enter') addTodo();
};

onMounted(fetchList);
</script>

<template>
  <div class="todo-page">
    <h2>Todo List</h2>
    <p class="subtitle">SQLite + GORM demo</p>

    <div class="input-row">
      <input
        v-model="newTitle"
        class="input"
        placeholder="输入待办事项..."
        @keydown="handleKeydown"
      />
      <button class="btn-add" @click="addTodo">添加</button>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <ul v-else class="todo-list">
      <li v-for="item in todos" :key="item.id" :class="{ done: item.done }">
        <input
          type="checkbox"
          :checked="item.done"
          class="checkbox"
          @change="toggleTodo(item.id)"
        />
        <span class="title">{{ item.title }}</span>
        <span class="time">{{ new Date(item.createdAt).toLocaleString() }}</span>
        <button class="btn-del" @click="deleteTodo(item.id)">删除</button>
      </li>
    </ul>

    <p v-if="!loading && todos.length === 0" class="empty">暂无数据，添加一条吧</p>
  </div>
</template>

<style scoped>
.todo-page {
  max-width: 640px;
  margin: 0 auto;
}

h2 {
  font-size: 1.5rem;
  margin-bottom: 0.25rem;
}

.subtitle {
  color: #6b7b8d;
  font-size: 0.85rem;
  margin-bottom: 1.5rem;
}

.input-row {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}

.input {
  flex: 1;
  border: 1px solid #2d3a4a;
  border-radius: 6px;
  outline: none;
  height: 36px;
  line-height: 36px;
  padding: 0 12px;
  color: #fff;
  background-color: #15202b;
  font-size: 0.9rem;
}

.input:focus {
  border-color: #3b82f6;
}

.btn-add {
  height: 36px;
  padding: 0 16px;
  border: none;
  border-radius: 6px;
  background-color: #3b82f6;
  color: #fff;
  font-size: 0.9rem;
  cursor: pointer;
  white-space: nowrap;
}

.btn-add:hover {
  background-color: #2563eb;
}

.loading,
.empty {
  text-align: center;
  color: #6b7b8d;
  padding: 2rem 0;
}

.todo-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.todo-list li {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.6rem 0.75rem;
  background-color: #15202b;
  border-radius: 6px;
  border: 1px solid #2d3a4a;
}

.todo-list li.done .title {
  text-decoration: line-through;
  color: #4a5568;
}

.checkbox {
  width: 16px;
  height: 16px;
  cursor: pointer;
  accent-color: #3b82f6;
}

.title {
  flex: 1;
  font-size: 0.9rem;
}

.time {
  font-size: 0.75rem;
  color: #4a5568;
  white-space: nowrap;
}

.btn-del {
  padding: 4px 10px;
  border: none;
  border-radius: 4px;
  background-color: transparent;
  color: #6b7b8d;
  font-size: 0.8rem;
  cursor: pointer;
}

.btn-del:hover {
  background-color: #2d1f1f;
  color: #ef4444;
}
</style>
