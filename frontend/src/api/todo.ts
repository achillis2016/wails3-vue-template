import { TodoService } from '@bindings/demo01/services/todo';
import type { Todo } from '@bindings/demo01/model';
import { handleError } from './utils';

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
      return (await TodoService.Add(title))!;
    } catch (err) {
      throw new Error(handleError('todo.add', err));
    }
  },

  async toggle(id: number): Promise<Todo> {
    try {
      return (await TodoService.Toggle(id))!;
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
