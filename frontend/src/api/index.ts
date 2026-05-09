/**
 * API 封装层 — 统一处理 Wails bindings 调用。
 *
 * 新增 service 调用时，在这里封装方法，提供统一的错误处理和类型提示。
 * 组件中直接 import { xxx } from '@/api' 即可使用。
 */

// 示例：封装 GreetService
// import { GreetService } from '../../bindings/demo01/services/greet';
//
// export async function greet(name: string): Promise<string> {
//   try {
//     return await GreetService.Greet(name);
//   } catch (err) {
//     console.error('[api] greet failed:', err);
//     throw err;
//   }
// }

export {};
