/** 前端通用类型声明 */

/** 与后端 model.R[T] 对应 */
export interface ApiResult<T> {
  code: number;
  msg: string;
  data: T;
}
