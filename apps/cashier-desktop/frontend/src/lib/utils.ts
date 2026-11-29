import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'

/** 合并并返回组件的样式类名。 */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
