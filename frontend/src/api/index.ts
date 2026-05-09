/**
 * API 封装层 — 统一处理 Wails bindings 调用与错误处理。
 *
 * 新增 service 调用时，在此文件中封装方法，提供统一的错误处理。
 * 组件中直接 import { todoApi } from '@/api' 即可使用。
 */

import { TodoService } from '@bindings/demo01/services/todo';
import type { Todo } from '@bindings/demo01/model';

// ── 工具函数 ──

/** 将 Go 返回的 error 字符串解析为可读消息 */
function unwrapError(err: unknown): string {
  const msg = String(err);
  // Go AppError 格式: "[1001] failed to create todo"
  const match = msg.match(/^\[(\d+)\]\s*(.*)$/);
  if (match) {
    return match[2];
  }
  return msg;
}

/** 统一错误处理：打印日志并返回用户可读消息 */
function handleError(label: string, err: unknown): string {
  console.error(`[api] ${label} failed:`, err);
  return unwrapError(err);
}

// ── Todo API ──

export const todoApi = {
  async list(): Promise<Todo[]> {
    try {
      return await TodoService.List();
    } catch (err) {
      throw new Error(handleError('todo.list', err));
    }
  },

  async add(title: string): Promise<Todo> {
    try {
      return await TodoService.Add(title);
    } catch (err) {
      throw new Error(handleError('todo.add', err));
    }
  },

  async toggle(id: number): Promise<Todo> {
    try {
      return await TodoService.Toggle(id);
    } catch (err) {
      throw new Error(handleError('todo.toggle', err));
    }
  },

  async delete(id: number): Promise<void> {
    try {
      await TodoService.Delete(id);
    } catch (err) {
      throw new Error(handleError('todo.delete', err));
    }
  },
};
