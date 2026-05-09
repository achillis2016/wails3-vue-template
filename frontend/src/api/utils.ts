/** 将 Go 返回的 error 字符串解析为可读消息 */
export function unwrapError(err: unknown): string {
  const msg = String(err);
  const match = msg.match(/^\[(\d+)\]\s*(.*)$/);
  if (match) {
    return match[2];
  }
  return msg;
}

/** 统一错误处理：打印日志并返回用户可读消息 */
export function handleError(label: string, err: unknown): string {
  console.error(`[api] ${label} failed:`, err);
  return unwrapError(err);
}
